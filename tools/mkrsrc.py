import struct,sys,io
from PIL import Image,ImageDraw,ImageFont
def icon_png(sz):
    S=sz*4
    im=Image.new('RGBA',(S,S),(0,0,0,0)); d=ImageDraw.Draw(im)
    # gradient square
    g=Image.new('RGBA',(S,S))
    px=g.load()
    for y in range(S):
        for x in range(S):
            t=(x+y)/(2*S)
            px[x,y]=(int(42+(106-42)*t),int(91+(63-91)*t),int(215+(208-215)*t),255)
    m=Image.new('L',(S,S),0); ImageDraw.Draw(m).rounded_rectangle((0,0,S-1,S-1),radius=int(S*0.22),fill=255)
    im.paste(g,(0,0),m)
    f=None
    for c in ('/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf','/usr/share/fonts/dejavu/DejaVuSans-Bold.ttf'):
        try: f=ImageFont.truetype(c,int(S*0.46)); break
        except Exception: pass
    d=ImageDraw.Draw(im)
    w=d.textlength('DF',font=f); d.text(((S-w)/2,S*0.50),'DF',font=f,fill=(255,255,255,255),anchor='lm')
    # small gear-ish ring accent
    im=im.resize((sz,sz),Image.LANCZOS)
    b=io.BytesIO(); im.save(b,'PNG'); return b.getvalue()
def u16(x): return struct.pack('<H',x)
def u32(x): return struct.pack('<I',x)
def pad4(b): return b+b'\0'*((-len(b))%4)
def wstr(s): return (s+'\0').encode('utf-16le')
def vs_node(key,value=b'',vlen=0,typ=0,children=b''):
    k=wstr(key); head=u16(0)+u16(vlen)+u16(typ)+k
    head=pad4(head)  # header up to value aligned
    body=head+value
    body=pad4(body)+children
    return u16(len(body)+0)[:0]+struct.pack('<H',len(body)+2+0)[:0]+b'' if False else None
def node(key,value=b'',vlen=0,typ=0,children=b''):
    k=wstr(key)
    b=struct.pack('<HHH',0,vlen,typ)+k
    b=pad4(b)+value
    if children: b=pad4(b)+children
    b=struct.pack('<H',len(b))+b[2:]
    return b
def version_info(lang,fv,strings):
    ff=struct.pack('<IIIIIIIIIIIII',0xFEEF04BD,0x10000,(fv[0]<<16)|fv[1],(fv[2]<<16)|fv[3],(fv[0]<<16)|fv[1],(fv[2]<<16)|fv[3],0x3F,0,0x40004,1,0,0,0)
    ss=b''
    for k,v in strings:
        n=node(k,wstr(v),len(v)+1,1); ss+=pad4(n)
    st=node('%04X04B0'%lang,b'',0,1,ss)
    sfi=node('StringFileInfo',b'',0,1,pad4(st))
    var=node('Translation',struct.pack('<HH',lang,0x04B0),4,0)
    vfi=node('VarFileInfo',b'',0,1,pad4(var))
    return node('VS_VERSION_INFO',ff,52,0,pad4(sfi)+pad4(vfi))
def build(lang,strings,fv,out):
    # resources: list of (type,id,lang,data)
    res=[]
    sizes=[256,48,32,16]
    pngs=[icon_png(s) for s in sizes]
    for i,p in enumerate(pngs): res.append((3,i+1,lang,p))
    grp=struct.pack('<HHH',0,1,len(sizes))
    for i,s in enumerate(sizes): grp+=struct.pack('<BBBBHHIH',0 if s==256 else s,0 if s==256 else s,0,0,1,32,len(pngs[i]),i+1)
    res.append((14,1,lang,grp))
    res.append((16,1,lang,version_info(lang,fv,strings)))
    types=sorted(set(r[0] for r in res))
    # layout: root dir, type dirs, name dirs, lang dirs, data entries, data
    def dir_size(n): return 16+8*n
    root_off=0; off=dir_size(len(types))
    tdir={}; 
    for t in types:
        names=sorted(set(r[1] for r in res if r[0]==t)); tdir[t]=(off,names); off+=dir_size(len(names))
    ndir={}
    for t in types:
        for n in tdir[t][1]:
            langs=sorted(set(r[2] for r in res if r[0]==t and r[1]==n)); ndir[(t,n)]=(off,langs); off+=dir_size(len(langs))
    dent={}
    for r in res: dent[(r[0],r[1],r[2])]=off; off+=16
    data_off=off; blob=b''; dpos={}
    for r in res:
        dpos[(r[0],r[1],r[2])]=data_off+len(blob); blob+=pad4(r[3])
    raw=bytearray()
    def dirhdr(entries):
        return struct.pack('<IIHHHH',0,0,0,0,0,len(entries))+b''.join(struct.pack('<II',a,b) for a,b in entries)
    raw+=dirhdr([(t,0x80000000|tdir[t][0]) for t in types])
    for t in types: raw+=dirhdr([(n,0x80000000|ndir[(t,n)][0]) for n in tdir[t][1]])
    for t in types:
        for n in tdir[t][1]: raw+=dirhdr([(l,dent[(t,n,l)]) for l in ndir[(t,n)][1]])
    relocs=[]
    for r in res:
        k=(r[0],r[1],r[2]); assert len(raw)==dent[k]
        relocs.append(len(raw)); raw+=struct.pack('<IIII',dpos[k],len(r[3]),0,0)
    assert len(raw)==data_off; raw+=blob
    sec=bytes(raw)
    nrel=len(relocs)
    ptr_raw=20+40; ptr_rel=ptr_raw+len(sec); ptr_sym=ptr_rel+10*nrel
    fh=struct.pack('<HHIIIHH',0x8664,1,0,ptr_sym,2,0,0)
    sh=b'.rsrc\0\0\0'+struct.pack('<IIIIIIHHI',0,0,len(sec),ptr_raw,ptr_rel,0,nrel,0,0x40000040)
    rel=b''.join(struct.pack('<IIH',r,0,3) for r in relocs)
    sym=b'.rsrc\0\0\0'+struct.pack('<IhHBB',0,1,0,3,1)
    aux=struct.pack('<IHHIHBBBBB',len(sec),nrel,0,0,0,0,0,0,0,0)[:18]
    syms=sym+aux
    open(out,'wb').write(fh+sh+sec+rel+syms+u32(4))
if __name__=='__main__':
    lang=0x0407 if sys.argv[1]=='de' else 0x0409
    de=lang==0x0407
    S=[('CompanyName','@Daniel_F.'),
       ('FileDescription','GS860x Adaption Tool – '+('Lesen und Löschen der ZF-5HP-Adaptionen (BMW GS8.60.x)' if de else 'read and delete the ZF 5HP adaptions (BMW GS8.60.x)')),
       ('FileVersion','1.5.0.0'),('InternalName','GS860x_Adaption_Tool'),
       ('LegalCopyright','© @Daniel_F.'),
       ('OriginalFilename','GS860x_Adaption_Tool_v1.5_%s.exe'%sys.argv[1].upper()),
       ('ProductName','GS860x Adaption Tool'),('ProductVersion','1.5'),
       ('Comments','BMW GS8.60.0 / GS8.60.2 / GS8.60.4 · ZF 5HP18 / 5HP24 / 5HP19')]
    build(lang,S,(1,5,0,0),sys.argv[2])
