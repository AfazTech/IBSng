import sys, os, pg
original_connect=pg.connect
def connect_legacy(dbname,host,port,opt,tty,user,password):
    if tty is not None: raise ValueError('unsupported tty parameter')
    return original_connect(dbname,host,port,opt,user,password)
pg.connect=connect_legacy
sys.path.insert(0,'/usr/local/IBSng')
import core.main
core.main.init()
print('CORE_INIT_OK')
sys.stdout.flush()
os._exit(0)
