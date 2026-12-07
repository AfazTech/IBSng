#!/usr/bin/env python3
"""Extracted-source tests of pinned legacy billing methods, not a running IBSng service.
Only reviewed individual method bodies are loaded; no legacy imports or I/O.
"""
import json,re,subprocess,textwrap,unittest
from types import SimpleNamespace as NS
BASE="3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"
def load(path,name,env=None):
    lines=subprocess.check_output(["git","show",BASE+":"+path]).decode().expandtabs(8).splitlines()
    matches=[i for i,l in enumerate(lines) if re.match(r"^    def "+re.escape(name)+r"\(",l)]
    if len(matches)!=1: raise ValueError((path,name,matches))
    start=matches[0]; end=start+1
    while end<len(lines):
        l=lines[end]
        if l.strip() and not l.lstrip().startswith("#") and len(l)-len(l.lstrip())<=4: break
        end+=1
    ns=dict(env or {})
    exec(compile(textwrap.dedent("\n".join(lines[start:end])),path+":"+str(start+1),"exec"),ns)
    return ns[name]
class LegacyDict(dict):
    def iterkeys(self): return iter(self.keys())
def internet(cpm,cpk,seconds,bytes_used):
    f=load("core/charge/internet_charge.py","calcInstanceRuleCreditUsage",dict(time=NS(time=lambda:1000.+seconds),CHARGE_DEBUG=False))
    r=NS(cpm=cpm,cpk=cpk,calcRuleTransferUsage=lambda u,i:bytes_used)
    return f(None,NS(charge_info=NS(effective_rules=[r],rule_start=[1000.])),1,False)
def voip(seconds,free=0,cpm=60,minimum=0,round_to=0,round_result=True):
    f=load("core/charge/voip_charge.py","calcInstanceRuleCreditUsage")
    p=NS(getMinChargableDuration=lambda:minimum,getRoundTo=lambda:round_to,getCPM=lambda:cpm)
    r=NS(getPrefixObj=lambda u,i:p)
    t=NS(getCallEndTime=lambda i:1000.+seconds,getCallStartTime=lambda i:1000.)
    u=NS(getTypeObj=lambda:t,charge_info=NS(effective_rules=[r],rule_start=[1000.],remaining_free_seconds=[free]))
    return f(None,u,1,round_result)
def priority(ras,ports):
    return load("core/charge/charge_rule.py","__calcPriority")(NS(ras_id=ras,ports=ports,ALL="_ALL_"))
def prefix(number,p):
    return load("core/charge/voip_tariff/tariff.py","findPrefix")(NS(prefixes_code=LegacyDict(p),getPrefixByCode=lambda k:p[k]),number)
def transfer(start,current):
    f=load("core/charge/internet_charge_rule.py","calcRuleInOutUsage")
    return f(None,NS(getTypeObj=lambda:NS(getInOutBytes=lambda i:current),charge_info=NS(rule_start_inout=[start])),1)
CASES=[
("internet.time_only",lambda:internet(60,0,90,0),90.),
("internet.traffic_only",lambda:internet(0,2,0,3072),6.),
("internet.combined",lambda:internet(60,2,90,3072),96.),
("internet.zero_rates",lambda:internet(0,0,100,10000),0),
("internet.fractional_kib",lambda:internet(0,2,0,512),1.),
("internet.nonpositive_rates",lambda:internet(-1,-2,90,3072),0),
("voip.free_seconds",lambda:voip(30,free=10),20.),
("voip.within_free",lambda:voip(5,free=10,minimum=60),0),
("voip.minimum",lambda:voip(10,minimum=30,round_to=60),30.),
("voip.round_up",lambda:voip(61,round_to=60),120.),
("voip.exact_multiple_extra_unit",lambda:voip(60,round_to=60),120.),
("voip.no_round",lambda:voip(61,round_to=60,round_result=False),61.),
("voip.zero_rate",lambda:voip(61,cpm=0,round_to=60),0),
("rule.both_wildcard",lambda:priority("_ALL_",["_ALL_"]),0),
("rule.port_specific",lambda:priority("_ALL_",["p"]),1),
("rule.nas_specific",lambda:priority(1,["_ALL_"]),2),
("rule.both_specific",lambda:priority(1,["p"]),3),
("prefix.longest",lambda:prefix("123456",{"1":"a","123":"b","12":"c"}),"b"),
("prefix.no_match",lambda:prefix("987",{"1":"a"}),None),
("prefix.empty_not_fallback",lambda:prefix("987",{"":"a"}),None),
("traffic.delta",lambda:transfer((100,200),(400,700)),(300,500)),
("traffic.counter_reset_negative",lambda:transfer((100,200),(10,20)),(-90,-180)),
]
class Characterization(unittest.TestCase): pass
def make_case(run,expected):
    def test(self): self.assertEqual(run(),expected)
    return test
for name,run,expected in CASES:
    setattr(Characterization,"test_"+name.replace(".","_"),make_case(run,expected))
if __name__=="__main__":
    result=unittest.TextTestRunner(verbosity=2).run(unittest.defaultTestLoader.loadTestsFromTestCase(Characterization))
    if not result.wasSuccessful(): raise SystemExit(1)
    print(json.dumps({"baseline":BASE,"method":"extracted-source Python 3 synthetic fixtures","cases":[{"name":n,"expected":e,"observed":f()} for n,f,e in CASES]},sort_keys=True))
