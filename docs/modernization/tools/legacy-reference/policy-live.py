import os,sys,time,uuid,json,traceback,xmlrpclib,pg,threading,crypt
BASE='/usr/local/IBSng'
original_connect=pg.connect
def connect_legacy(dbname,host,port,opt,tty,user,password):
    if tty is not None: raise ValueError('unsupported tty parameter')
    return original_connect(dbname,host,port,opt,user,password)
pg.connect=connect_legacy
# Legacy driver compatibility: old financial code expects float numeric values.
# Reference only; modern ledger MUST use exact arithmetic.
pg.set_decimal(float)
sys.path.insert(0,BASE)
def connect():
    return original_connect('IBSng','/run/ibs-audit-db',55432,None,'ibs',None)
db=connect()
# Synthetic database only. Never use these credentials outside the lab.
pw='Audit_'+uuid.uuid4().hex
db.query("UPDATE admins SET password='%s', deposit=1000000 WHERE admin_id=0" % crypt.crypt(pw,'$1$audit123$'))
db.close()
from core.debug import thread_debug
from core.event import event
from core import ibs_exceptions
import core.main
thread_debug.debug_me()
core.main.init()
# Lab-only: restore missing module reference, no business logic changed.
from core import defs as lab_defs
from core.user import attr_updater as lab_attr_updater
lab_attr_updater.defs=lab_defs
from core.event import event
t=threading.Thread(target=event.startLoop);t.daemon=True;t.start()
rpc=xmlrpclib.ServerProxy('http://127.0.0.1:1235')
def call(method,**kw):
    d=dict(auth_type='ADMIN',auth_name='system',auth_pass=pw)
    d.update(kw)
    return getattr(rpc,method)(d)
def check(name,condition,detail=None):
    if not condition: raise AssertionError(name)
    print(json.dumps(dict(test=name,status='PASS',detail=detail),sort_keys=True));sys.stdout.flush()

try:
    #!/usr/bin/env python2
    """Synthetic source-level reference checks for inventory gaps; no network or external commands."""
    import sys,json,time,imp
    sys.path.insert(0,'/usr/local/IBSng')
    from core.ippool.ippool import IPPoolContainer
    from core.snapshot.realtime_snapshot import SnapShot
    MultiLogin=imp.load_source('audit_multilogin','/usr/local/IBSng/core/user/plugins/multilogin.py').MultiLogin
    IdleTimeoutUserPlugin=imp.load_source('audit_idle_timeout','/usr/local/IBSng/core/user/plugins/idle_timeout.py').IdleTimeoutUserPlugin
    SessionTimeoutUserPlugin=imp.load_source('audit_session_timeout','/usr/local/IBSng/core/user/plugins/session_timeout.py').SessionTimeoutUserPlugin
    LimitMacPlugin=imp.load_source('audit_limit_mac','/usr/local/IBSng/core/user/plugins/limit_mac.py').LimitMacPlugin
    LimitStationIPPlugin=imp.load_source('audit_limit_station_ip','/usr/local/IBSng/core/user/plugins/limit_station_ip.py').LimitStationIPPlugin
    LimitCallerIDPlugin=imp.load_source('audit_limit_callerid','/usr/local/IBSng/core/user/plugins/limit_callerid.py').LimitCallerIDPlugin
    AbsExpDate=imp.load_source('audit_abs_exp','/usr/local/IBSng/core/user/plugins/abs_exp.py').AbsExpDate
    RelExpDate=imp.load_source('audit_rel_exp','/usr/local/IBSng/core/user/plugins/rel_exp.py').RelExpDate
    from core.ibs_exceptions import LoginException,IPpoolFullException
    passed=[]
    def check(name,condition,detail=None):
     if not condition:raise AssertionError(name)
     passed.append(name);print json.dumps(dict(case=name,status="PASS",detail=detail),sort_keys=True)
    def reject(name,fn,exc):
     try:fn()
     except exc:check(name,True);return
     raise AssertionError(name)
    class Attr(dict):
     def hasAttr(self,n):return n in self
     def setAttr(self,n,v):self[n]=v
    class User(object):
     def __init__(self,attrs):self.attrs=Attr(attrs);self.instances=1
     def getLoadedUser(self):return self
     def getUserAttrs(self):return self.attrs
     def hasAttr(self,n):return self.attrs.hasAttr(n)
     def getUserID(self):return 1
    class Msg(Attr):
     def __init__(self,attrs=None):
      Attr.__init__(self,attrs or {});self.reply={"seed":1};self.t=long(time.time())
     def getReplyPacket(self):return self.reply
     def getTime(self):return self.t
    p=IPPoolContainer(["192.0.2.1","192.0.2.2"],"fixture")
    r={}
    check("ippool.allocate_fifo",p.setIPInPacket(r)=="192.0.2.1" and r["Framed-IP-Netmask"]=="255.255.255.255")
    p.useIP("192.0.2.2")
    reject("ippool.exhausted",p.getUsableIP,IPpoolFullException)
    reject("ippool.duplicate_reservation",lambda:p.useIP("192.0.2.2"),IPpoolFullException)
    p.freeIP("192.0.2.1");check("ippool.release",p.getUsableIP()=="192.0.2.1")
    p._reload(["192.0.2.2","192.0.2.3"]);p.freeIP("192.0.2.1")
    check("ippool.reload_removed_used",p.getFreeIPs()==["192.0.2.3"] and not p.hasIP("192.0.2.1"))
    s=SnapShot("synthetic",2)
    for i in range(5):s.add(i,100+i)
    check("snapshot.retention_observed",s.getDates()==[102,103,104] and s.getValues()==[2,3,4],{"configured":2,"observed":3})
    u=User({});m=MultiLogin(u);m.login(Msg());u.instances=2
    reject("multilogin.default_one",lambda:m.login(Msg()),LoginException)
    u=User({"multi_login":"2"});m=MultiLogin(u);m.login(Msg({"multi_login":False}));u.instances=2
    reject("multilogin.nas_veto",lambda:m.login(Msg()),LoginException)
    u=User({"idle_timeout":"90","session_timeout":"300"});msg=Msg()
    IdleTimeoutUserPlugin(u).login(msg);SessionTimeoutUserPlugin(u).login(msg)
    check("timeouts.reply",msg.reply["Idle-Timeout"]==90 and msg.reply["Session-Timeout"]==300)
    u=User({"limit_mac":"00:11:22:33:44:55"});p=LimitMacPlugin(u)
    p.login(Msg({"mac":"00:11:22:33:44:55"}));p.login(Msg());check("mac.allowed_and_absent",True)
    reject("mac.denied",lambda:p.login(Msg({"mac":"00:11:22:33:44:66"})),LoginException)
    u=User({"limit_station_ip":"192.0.2.0/24"});p=LimitStationIPPlugin(u)
    p.login(Msg({"station_ip":"192.0.2.7"}));p.login(Msg());check("station_ip.allowed_and_absent",True)
    reject("station_ip.denied",lambda:p.login(Msg({"station_ip":"198.51.100.1"})),LoginException)
    u=User({"limit_caller_id":"^555","limit_caller_id_allow_not_defined":"0"});p=LimitCallerIDPlugin(u)
    p.login(Msg({"caller_id":"555123"}));check("caller_id.regex",True)
    reject("caller_id.missing_denied",lambda:p.login(Msg()),LoginException)
    u=User({"limit_caller_id":"^555","limit_caller_id_allow_not_defined":"1"});LimitCallerIDPlugin(u).login(Msg());check("caller_id.missing_allowed",True)
    u=User({"abs_exp_date":long(time.time())-10});reject("absolute_expiration",lambda:AbsExpDate(u).login(Msg()),LoginException)
    u=User({"rel_exp_date":3600});p=RelExpDate(u);msg=Msg({"no_commit":True});p.login(msg)
    check("relative_expiration.no_commit","first_login" not in u.attrs and p.commit()=="")
    msg=Msg();p.login(msg);check("relative_expiration.first_login",u.attrs["first_login"]==msg.t)
    print json.dumps(dict(total=len(passed),passed=len(passed)),sort_keys=True)
except Exception:
    traceback.print_exc();sys.stdout.flush();sys.stderr.flush();os._exit(1)
sys.stdout.flush();os._exit(0)
