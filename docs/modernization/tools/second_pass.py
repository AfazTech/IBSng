#!/usr/bin/env python3
"""Independent structural second-pass check of the committed P00 catalogs."""
import json,pathlib,subprocess,re,collections
base='3a3d56c8f2b619b12901ca5d71a93899a14a0ccf'
d=pathlib.Path('docs/modernization')
def many(pattern):return [json.loads(l) for p in sorted(d.glob(pattern)) for l in p.read_text().splitlines() if l.strip()]
tree={}
for raw in subprocess.check_output(['git','ls-tree','-r','-z',base]).split(b'\0'):
 if raw:
  meta,p=raw.split(b'\t',1);tree[p.decode()]=meta.decode().split()[2]
manifest=many('audit/deep/paths-*.jsonl');assert len(manifest)==len(tree)==2147
assert {r['path']:r['sha'] for r in manifest}==tree
ledger=many('feature-ledger.jsonl');assert len({r['id'] for r in ledger})==len(ledger)
assert all(r['baseline_sha']==base and r['source_paths'] and all(p in tree for p in r['source_paths']) for r in ledger)
rpc=many('audit/semantic/rpc-bodies-*.jsonl');runtime=many('audit/runtime/rpc.jsonl')
assert len(rpc)==166 and {(r['name'],r['path'],r['line']) for r in rpc}=={(r['name'],r['path'],r['line']) for r in runtime}
def blob(p):return subprocess.check_output(['git','show',base+':'+p]).decode('utf8','replace')
for row in rpc:
 assert re.search(r'\bdef\s+'+re.escape(row['symbol'].split('.')[-1])+r'\s*\(',blob(row['path']).splitlines()[row['line']-1])
 assert any(e.get('symbol')==row['symbol'] and e.get('source_line')==row['line'] and e.get('kind')=='direct-python2-ast-source-contract' for r in ledger for e in r['evidence'])
symbols=many('audit/semantic/python-symbols-*.jsonl')
assert len(symbols)==454 and {r['path'] for r in symbols}=={p for p in tree if p.endswith('.py')}
assert sum(len(r['symbols']) for r in symbols)==4464
for r in symbols:
 assert r['sha']==tree[r['path']]
 lines=blob(r['path']).splitlines()
 for line,name in r['symbols']:
  assert 0<line<=len(lines)
  assert re.search(r'\bdef\s+'+re.escape(name.split('.')[-1])+r'\s*\(',lines[line-1]),(r['path'],line,name)
ui=many('audit/semantic/ui-contracts-*.jsonl')
expected={p for p in tree if p.startswith(('interface/IBSng/','interface/smarty/templates/','interface/smarty/plugins/')) and p.endswith(('.php','.tpl','.js'))}
assert len(ui)==577 and {r['path'] for r in ui}==expected
assert all(r['sha']==tree[r['path']] for r in ui)
wrappers=many('audit/semantic/php-rpc-wrappers-*.jsonl');assert len(wrappers)==148 and all(r['rpc'] in {x['name'] for x in rpc} for r in wrappers)
addons=many('audit/semantic/addon-contracts-*.jsonl');assert len(addons)==130 and {r['path'] for r in addons}=={p for p in tree if p.startswith('addons/') and not p.endswith(('.pyc','.pyo'))}
sql=many('audit/semantic/sql-history-*.jsonl');assert len(sql)==19 and {r['path'] for r in sql}=={p for p in tree if p.startswith('db/') and p.endswith('.sql')}
assert all(r['sha']==tree[r['path']] for r in addons+sql)
opts=[r for r in many('audit/semantic/settings-consumers-*.jsonl') if r.get('kind')=='nas-type-attribute']
assert len(opts)==78 and all(any(e['title']=='NAS option '+pathlib.Path(o['path']).stem+':'+o['setting'] for e in ledger) for o in opts)
bench=json.loads((d/'audit/runtime/concurrent-benchmark.json').read_text())
assert bench['exit_code']==0 and bench['assertions_passed']==19 and bench['observations']['sent']==bench['observations']['received']==200 and bench['observations']['errors']==0
out=dict(status='PASS',scope='independent structural and source-line second pass; not exhaustive semantic verification',baseline=base,head=subprocess.check_output(['git','rev-parse','HEAD'],text=True).strip(),paths=len(tree),ledger=len(ledger),rpc=len(rpc),python_files=len(symbols),python_symbols=4464,ui=len(ui),wrappers=len(wrappers),addons=len(addons),sql=len(sql),nas_options=len(opts),benchmark_assertions=19,states=dict(collections.Counter(r['status'] for r in ledger)))
print(json.dumps(out,sort_keys=True));pathlib.Path('../p00-review/second-pass.json').write_text(json.dumps(out,indent=2)+'\n')
