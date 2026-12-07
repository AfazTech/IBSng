import os,sys,marshal,imp
root='/audit/pinned-source'
out='/audit/bytecode-recompiled-oo'
suffix='c'
if sys.argv[1]=='optimized': suffix='o'
count=0
fail=[]
for path,dirs,files in os.walk(root):
    for name in sorted(files):
        if not name.endswith('.py'): continue
        p=os.path.join(path,name)
        if not os.path.isfile(p+suffix): continue
        relative=p[len(root)+1:]
        dest=os.path.join(out,relative+suffix)
        if not os.path.isdir(os.path.dirname(dest)): os.makedirs(os.path.dirname(dest))
        try:
            src=open(p,'rb').read()
            src=src.replace('\r\n','\n').replace('\r','\n')
            if not src.endswith('\n'): src+='\n'
            c=compile(src,relative,'exec')
            f=open(dest,'wb')
            f.write(imp.get_magic()+chr(0)*4+marshal.dumps(c))
            f.close()
            count+=1
        except Exception,e:
            fail.append((relative,str(e)))
print 'compiled',suffix,count,'failed',len(fail)
for item in fail: print repr(item)
