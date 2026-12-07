# Python 2.7 static audit; never import the legacy application.
import ast,os,sys,json,collections,hashlib
BASE='/audit/pinned-source'
OUT='/home/ibsaudit/semantic-audit'
if not os.path.isdir(OUT): os.mkdir(OUT)
def name(n):
    if isinstance(n,ast.Name): return n.id
    if isinstance(n,ast.Attribute): return name(n.value)+'.'+n.attr
    if isinstance(n,ast.Subscript): return name(n.value)+'[]'
    if isinstance(n,ast.Call): return name(n.func)+'()'
    return type(n).__name__
def strings(args):
    return [x.s for x in args if isinstance(x,ast.Str)]
def dump(n):
    return ast.dump(n)[:350] if n is not None else None
def body_contract(node):
    req=set(); auth=set(); perm=set(); defs=set(); calls=set(); errors=set(); returns=[]; checks=[]
    for n in ast.walk(node):
        if isinstance(n,ast.Call):
            fn=name(n.func); calls.add(fn)
            if fn=='request.checkArgs': req.update(strings(n.args))
            if fn=='request.needAuthType': auth.update(name(x) for x in n.args)
            if fn.endswith('.canDo') or fn.endswith('.checkPerm'): perm.update(strings(n.args))
            if fn.startswith('request.') and fn not in ('request.checkArgs','request.needAuthType'):
                checks.append([n.lineno,fn,strings(n.args)])
        elif isinstance(n,ast.Subscript) and isinstance(n.value,ast.Name) and n.value.id=='request' and isinstance(n.slice,ast.Index) and isinstance(n.slice.value,ast.Str): req.add(n.slice.value.s)
        elif isinstance(n,ast.Attribute) and isinstance(n.value,ast.Name) and n.value.id=='defs': defs.add(n.attr)
        elif isinstance(n,ast.Raise): errors.add(name(n.type) if n.type is not None else 're-raise')
        elif isinstance(n,ast.Return): returns.append([n.lineno,dump(n.value)])
    return dict(request_keys=sorted(req),auth_types=sorted(auth),permissions=sorted(perm),calls=sorted(calls),settings=sorted(defs),raise_types=sorted(errors),returns=returns,request_calls=checks)
paths={}; functions=[]; configs=[]; failures=[]; count=0
for root,dirs,files in os.walk(BASE):
    dirs.sort()
    for f in sorted(files):
        if not f.endswith('.py'): continue
        p=os.path.join(root,f); rel=p[len(BASE)+1:]; data=open(p,'rb').read()
        try: tree=ast.parse(data,rel)
        except (SyntaxError,ValueError,TypeError) as e:
            failures.append(dict(path=rel,error=str(e)));continue
        count+=1
        nodes=[]
        def walk(n,scope):
            for x in ast.iter_child_nodes(n):
                if isinstance(x,ast.ClassDef): walk(x,scope+[x.name])
                elif isinstance(x,ast.FunctionDef):
                    row=dict(path=rel,line=x.lineno,symbol='.'.join(scope+[x.name]),args=[name(a) for a in x.args.args],defaults=[dump(a) for a in x.args.defaults])
                    nodes.append(row)
                    if rel.startswith(('core/','radius_server/','addons/asterisk/agi-bin/states/')): functions.append((row,x))
                    walk(x,scope+[x.name])
                else: walk(x,scope)
        walk(tree,[])
        paths[rel]=dict(path=rel,sha=hashlib.sha1('blob '+str(len(data))+'\0'+data).hexdigest(),symbols=[[x['line'],x['symbol']] for x in nodes])
        for x in ast.walk(tree):
            if isinstance(x,ast.Attribute) and isinstance(x.value,ast.Name) and x.value.id=='defs':
                configs.append(dict(path=rel,line=x.lineno,setting=x.attr))
            if isinstance(x,ast.Assign) and rel.startswith('core/ras/rases/') and any(isinstance(t,ast.Name) and t.id=='type_attrs' for t in x.targets) and isinstance(x.value,ast.Dict):
                for key,val in zip(x.value.keys,x.value.values):
                    if isinstance(key,ast.Str):
                        configs.append(dict(path=rel,line=x.lineno,setting=key.s,kind='nas-type-attribute',default_type=type(val).__name__))
rpc=[json.loads(l) for l in open('/home/ibsaudit/runtime-catalog/rpc.jsonl') if l.strip()]
lookup={(x[0]['path'],x[0]['line']):x for x in functions}
rpcrows=[]
for r in rpc:
    key=(r['path'],r['line'])
    if key not in lookup:
        failures.append(dict(kind='rpc-anchor',name=r['name'],path=r['path'],line=r['line']));continue
    row,node=lookup[key]
    rpcrows.append(dict(row,name=r['name'],contract=body_contract(node)))
def write(k,rows):
    chunk=[];size=0;part=0
    for row in rows:
        s=json.dumps(row,sort_keys=True,ensure_ascii=True,separators=(',',':'))+'\n'
        if chunk and size+len(s)>47000:
            open(os.path.join(OUT,k+'-%02d.jsonl'%part),'w').write(''.join(chunk));part+=1;chunk=[];size=0
        chunk.append(s);size+=len(s)
    if chunk:open(os.path.join(OUT,k+'-%02d.jsonl'%part),'w').write(''.join(chunk))
write('python-symbols',[paths[k] for k in sorted(paths)])
write('rpc-bodies',sorted(rpcrows,key=lambda r:r['name']))
write('settings-consumers',sorted(configs,key=lambda r:(r['path'],r['line'],r['setting'])))
write('failures',failures)
print(json.dumps(dict(parsed=count,functions=sum(len(r['symbols']) for r in paths.values()),rpc_bodies=len(rpcrows),settings_references=len(configs),nas_options=sum(x.get('kind')=='nas-type-attribute' for x in configs),failures=failures),sort_keys=True))
