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
def runtime_catalog():
    import inspect
    from core.server import handlers_manager
    from core.user import user_main
    from core.admin import perm_loader
    from core.ras import ras_main
    from core import defs
    def where(obj):
        path=inspect.getsourcefile(obj) or ''
        if path.startswith(BASE+'/'): path=path[len(BASE)+1:]
        try: line=inspect.getsourcelines(obj)[1]
        except (IOError,TypeError): line=None
        return dict(path=path,line=line)
    catalog={}
    catalog['rpc']=[dict(name=ns+'.'+name,**where(getattr(handler,name))) for ns,handler in handlers_manager.getManager()._HandlersManager__handler_instances.items() for name in handler.getHandlerMethods()]
    catalog['permissions']=[dict(name=name,**where(obj.__class__)) for name,obj in perm_loader.getLoader().getAllPerms().items()]
    am=user_main.getAttributeManager()
    catalog['attributes']=[dict(name=name,operation=op,handler=obj.getName(),**where(obj.__class__)) for op,handlers in [('change',am.change_attr_handlers),('delete',am.delete_attr_handlers),('parse',am.parse_attr_handlers)] for name,obj in handlers.items()]
    catalog['user_plugins']=[dict(name=name,priority=priority,**where(cls)) for priority,items in enumerate(user_main.getUserPluginManager()._UserPluginManager__plugin_classes) for cls,name in items]
    catalog['nas']=[dict(name=name,**where(cls)) for name,cls in ras_main.getFactory().ras_classes.items()]
    catalog['settings']=[dict(name=name) for name in sorted(defs.getDefsLoader().getAllVars())]
    d=connect()
    catalog['columns']=d.query("select table_name,column_name,ordinal_position,data_type,is_nullable,column_default,numeric_precision,numeric_scale from information_schema.columns where table_schema='public' order by table_name,ordinal_position").dictresult()
    catalog['constraints']=d.query("select conrelid::regclass::text as table_name,conname,pg_get_constraintdef(oid) as definition from pg_constraint where connamespace='public'::regnamespace order by conrelid,conname").dictresult()
    catalog['indexes']=d.query("select tablename,indexname,indexdef from pg_indexes where schemaname='public' order by tablename,indexname").dictresult()
    catalog['functions']=d.query("select proname,pg_get_function_identity_arguments(oid) as arguments,pg_get_function_result(oid) as result from pg_proc where pronamespace='public'::regnamespace order by proname").dictresult()
    d.close()
    out='/home/ibsaudit/runtime-catalog'
    if not os.path.exists(out): os.mkdir(out)
    for k,rows in catalog.items():
        with open(os.path.join(out,k+'.jsonl'),'w') as f:
            for r in sorted(rows,key=lambda x:json.dumps(x,sort_keys=True,default=str)):
                f.write(json.dumps(r,sort_keys=True,default=str)+'\n')
    print(json.dumps(dict(test='runtime.catalog',status='PASS',detail=dict((k,len(v)) for k,v in catalog.items())),sort_keys=True))
    sys.stdout.flush()

def main():
    runtime_catalog()
    types=call('ras.getRasTypes')
    check('rpc.admin_authenticated',isinstance(types,list) and 'Mikrotik' in types,types)
    try: call('ras.getRasTypes',auth_pass='invalid-'+uuid.uuid4().hex)
    except xmlrpclib.Fault: check('rpc.wrong_password_denied',True)
    else: raise AssertionError('wrong password accepted')
    try: call('ras.getRasTypes',auth_type='ANONYMOUS',auth_name='',auth_pass='')
    except xmlrpclib.Fault: check('rpc.anonymous_protected_denied',True)
    else: raise AssertionError('anonymous accepted')
    suffix=uuid.uuid4().hex[:8]
    group='audit_'+suffix;charge='audit_'+suffix;username='audit_'+suffix
    call('group.addNewGroup',group_name=group,comment='Synthetic audit')
    check('rpc.group_creation',group in call('group.listGroups'))
    call('charge.addNewCharge',name=charge,comment='Synthetic audit',charge_type='Internet',visible_to_all="t")
    check('rpc.charge_creation',charge in call('charge.listCharges'))
    call('charge.addInternetChargeRule',charge_name=charge,rule_start='00:00:00',rule_end='23:59:59',cpm='0',cpk='0.5',assumed_kps='64',bandwidth_limit_kbytes='0',ras='_ALL_',ports='_ALL_',dows=dict((str(i),v) for i,v in enumerate(['Monday','Tuesday','Wednesday','Thursday','Friday','Saturday','Sunday'])),tx_leaf_name='',rx_leaf_name='')
    rules=call('charge.listChargeRules',charge_name=charge)
    check('rpc.tariff_rule_created',len(rules)==1)
    call('group.updateGroupAttrs',group_name=group,attrs={'normal_charge':charge},to_del_attrs={})
    ids=call('user.addNewUsers',count=1,credit='1000',owner_name='system',group_name=group,credit_comment='Synthetic audit')
    check('rpc.user_created',len(ids)==1)
    uid=str(ids[0]);upw='auditpass_'+suffix
    call('user.updateUserAttrs',user_id=uid,attrs={'normal_username':username,'normal_password':upw,'normal_generate_password':0,'normal_generate_password_len':8,'normal_save_usernames':False},to_del_attrs={})
    info=call('user.getUserInfo',user_id=uid)
    check('rpc.user_readback',bool(info))
    secret='audit-secret-'+suffix
    ip='127.0.0.%d' % (2+(int(suffix[:2],16)%240))
    call('ras.addNewRas',ras_ip=ip,ras_type='Mikrotik',radius_secret=secret,ras_description='audit_'+suffix,comment='Synthetic audit')
    call('ras.updateAttributes',ras_ip=ip,attrs={'mikrotik_snmp_enabled':0})
    check('rpc.nas_created',ip in call('ras.getActiveRasIPs'))
    from radius_server import rad_main
    from radius_server.pyrad import client,packet
    c=client.Client('127.0.0.1',secret=secret,dict=rad_main.getDictionary())
    c.retries=1;c.timeout=2;c.bind((ip,0))
    def auth(password,port):
        p=c.CreateAuthPacket(User_Name=username,NAS_Port=port,NAS_Port_Type='Ethernet')
        p['User-Password']=p.PwCrypt(password)
        return c.SendPacket(p)
    start=time.time();r=auth('wrong',9);check('radius.pap_reject',r.code==packet.AccessReject)
    samples=[]
    for i in range(50):
        a=time.time(); r=auth('wrong',100+i); samples.append((time.time()-a)*1000)
        if r.code!=packet.AccessReject: raise AssertionError('benchmark unexpected reply')
    samples.sort()
    check('baseline.radius_reject_50',True,dict(p50_ms=round(samples[24],3),p95_ms=round(samples[47],3),p99_ms=round(samples[49],3),requests=50,sequential=True))
    r=auth(upw,10);check('radius.pap_accept',r.code==packet.AccessAccept,r.code)
    def acct(status,**attrs):
        p=c.CreateAcctPacket(User_Name=username,NAS_Port=10,Acct_Status_Type=status,Framed_IP_Address='192.0.2.10',Acct_Session_Id='session-'+suffix,**attrs)
        return c.SendPacket(p)
    check('radius.accounting_start',acct('Start').code==packet.AccountingResponse)
    time.sleep(1.1)
    check('radius.accounting_interim',acct('Alive',Acct_Input_Octets=1024,Acct_Output_Octets=2048).code==packet.AccountingResponse)
    check('radius.accounting_stop',acct('Stop',Acct_Input_Octets=1024,Acct_Output_Octets=2048,Acct_Terminate_Cause='User-Request').code==packet.AccountingResponse)
    d=connect()
    row=d.query("SELECT u.credit,count(l.connection_log_id),count(case when l.successful then 1 end),coalesce(sum(case when l.successful then l.credit_used else 0 end),0) FROM users u LEFT JOIN connection_log l ON l.user_id=u.user_id WHERE u.user_id="+str(int(uid))+" GROUP BY u.credit").getresult()[0]
    detail=dict(credit=float(row[0]),total_logs=int(row[1]),successful_logs=int(row[2]),successful_credit=float(row[3]))
    print(json.dumps(dict(test='db.reconciliation_observed',detail=detail),sort_keys=True));sys.stdout.flush()
    check('db.successful_connection_log',detail['successful_logs']==1,detail)
    check('db.credit_reconciliation',abs(detail['credit']-998.5)<1e-8 and abs(detail['successful_credit']-1.5)<1e-8,detail)
    d.close()
    import Queue,resource,math
    jobs=Queue.Queue(200); outcomes=Queue.Queue()
    count=200; rate=100; workers=5
    def worker():
        local=client.Client('127.0.0.1',secret=secret,dict=rad_main.getDictionary())
        local.retries=1; local.timeout=1; local.bind((ip,0))
        try:
            while True:
                job=jobs.get()
                if job is None: return
                before=time.time()
                try:
                    p=local.CreateAuthPacket(User_Name=username,NAS_Port=1000+job,NAS_Port_Type='Ethernet')
                    p['User-Password']=p.PwCrypt('wrong')
                    reply=local.SendPacket(p)
                    outcomes.put((time.time()-before,reply.code==packet.AccessReject,None))
                except Exception as e:
                    outcomes.put((time.time()-before,False,type(e).__name__))
        finally: local._CloseSocket()
    threads=[threading.Thread(target=worker) for i in range(workers)]
    for thread in threads: thread.daemon=True; thread.start()
    cpu0=resource.getrusage(resource.RUSAGE_SELF); start=time.time()
    for i in range(count):
        deadline=start+float(i)/rate
        delay=deadline-time.time()
        if delay>0: time.sleep(delay)
        jobs.put(i)
    for i in range(workers): jobs.put(None)
    for thread in threads: thread.join(3)
    elapsed=time.time()-start; cpu1=resource.getrusage(resource.RUSAGE_SELF)
    rows=[]
    while not outcomes.empty(): rows.append(outcomes.get())
    lat=sorted(x[0]*1000 for x in rows if x[1])
    errors=count-len(lat)
    def pct(q): return round(lat[int(math.ceil(q*len(lat)))-1],3) if lat else None
    detail=dict(sent=count,received=len(rows),errors=errors,workers=workers,offered_rps=rate,elapsed_s=round(elapsed,3),successful_rps=round(len(lat)/elapsed,3),p50_ms=pct(.5),p95_ms=pct(.95),p99_ms=pct(.99),cpu_seconds=round(cpu1.ru_utime+cpu1.ru_stime-cpu0.ru_utime-cpu0.ru_stime,3),rss_kib=cpu1.ru_maxrss,errors_by_type=sorted(set(str(x[2]) for x in rows if not x[1])))
    print(json.dumps(dict(test='baseline.concurrent_radius_reject_200',status='PASS' if errors==0 else 'FAIL',detail=detail),sort_keys=True));sys.stdout.flush()
    if errors: raise AssertionError('concurrent benchmark errors')
if __name__=='__main__':
    try: main()
    except Exception:
        traceback.print_exc();sys.stdout.flush();sys.stderr.flush();os._exit(1)
    sys.stdout.flush();os._exit(0)
