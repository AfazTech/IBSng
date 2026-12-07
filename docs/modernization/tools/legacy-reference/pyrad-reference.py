#!/usr/bin/env python2
"""Synthetic packet-level reference fixtures. No sockets or real credentials."""
import os,sys,json,struct,hashlib
BASE='/audit/pinned-source'
sys.path.insert(0,BASE)
from radius_server.pyrad import packet,dictionary
from core.lib.mschap import mschap,mppe
D=dictionary.Dictionary(os.path.join(BASE,'radius_server/dictionary'),os.path.join(BASE,'radius_server/dictionary.usr'),os.path.join(BASE,'radius_server/dictionary.sip'),os.path.join(BASE,'radius_server/dictionary.ser'))
results=[]
def check(name,condition):
    results.append(dict(case=name,status='PASS' if condition else 'FAIL'))
    print(json.dumps(results[-1],sort_keys=True));sys.stdout.flush()
def fresh():
    return packet.AuthPacket(id=7,secret='synthetic-shared-key',authenticator='0123456789abcdef',dict=D)
def parse(p):
    return packet.AuthPacket(packet=p.RequestPacket(),secret=p.secret,dict=D)
p=fresh();p['User-Password']=p.PwCrypt('synthetic-password')
check('pap_roundtrip',parse(p).PwDecrypt(parse(p)['User-Password'][0])=='synthetic-password')
check('pap_wrong_secret',packet.AuthPacket(packet=p.RequestPacket(),secret='wrong-key',dict=D).PwDecrypt(p['User-Password'][0])!='synthetic-password')
for explicit in [True,False]:
    p=fresh();challenge='abc123456789xyz!' if explicit else p.authenticator
    p['CHAP-Password']='\x09'+hashlib.md5('\x09'+'synthetic-password'+challenge).digest()
    if explicit:p['CHAP-Challenge']=challenge
    r=parse(p)
    check('chap_'+('explicit' if explicit else 'authenticator')+'_positive',r.checkChapPassword('synthetic-password'))
    check('chap_'+('explicit' if explicit else 'authenticator')+'_negative',not r.checkChapPassword('wrong'))
check('chap_absent',not fresh().checkChapPassword('synthetic-password'))
p=fresh();challenge='12345678'
p['MS-CHAP-Challenge']=challenge;p['MS-CHAP-Response']='\x01\x01'+'\x00'*24+mschap.generate_nt_response_mschap(challenge,'Synthetic')
r=parse(p)
check('mschap_v1_positive',r.checkMSChapPassword('Synthetic'))
check('mschap_v1_negative',not r.checkMSChapPassword('Wrong'))
# RFC 2759 section 9.2 public known-answer vector
a='5B5D7C7D7B3F2F3E3C2C602132262628'.decode('hex')
peer='21402324255E262A28295F2B3A337C7E'.decode('hex')
nt='82309ECD8D708B5EA08FAA3981CD83544233114A3D85D6DF'.decode('hex')
p=fresh();p['MS-CHAP-Challenge']=a;p['MS-CHAP2-Response']='\x07\x00'+peer+'\x00'*8+nt
r=parse(p)
check('mschap_v2_rfc2759',r.checkMSChap2Password('User','clientPass'))
check('mschap_v2_wrong_password',not r.checkMSChap2Password('User','wrong'))
check('mschap_v2_authenticator_response',r.generateMSChap2AuthenticatorResponse('User','clientPass').upper()=='\x07S=407A5589115FD0D6209F510FE9C04566932CDA56')
p=fresh();p.code=packet.AccessAccept;p.addMSChapMPPEkeys('Synthetic')
check('mppe_v1_fields',len(p['MS-CHAP-MPPE-Keys'][0])==32 and p.has_key('MS-MPPE-Encryption-Policy') and p.has_key('MS-MPPE-Encryption-Types'))
p=fresh();p.code=packet.AccessAccept;p.addMSChap2MPPEkeys('clientPass',nt)
check('mppe_v2_fields',len(p['MS-MPPE-Send-Key'][0])==34 and len(p['MS-MPPE-Recv-Key'][0])==34 and p.has_key('MS-MPPE-Encryption-Policy') and p.has_key('MS-MPPE-Encryption-Types'))
# SIP Digest qop absent (legacy RFC 2069 style); independent MD5 formulation.
p=fresh()
username,realm,nonce,method,uri,password='synthetic','test.example','nonce','REGISTER','sip:test.example','password'
ha1=hashlib.md5(':'.join((username,realm,password))).hexdigest()
ha2=hashlib.md5(method+':'+uri).hexdigest()
response=hashlib.md5(ha1+':'+nonce+':'+ha2).hexdigest()
p['Digest-Response']=response
# Attribute 207 contains individual digest sub-TLVs.
for tag,value in [(1,realm),(2,nonce),(3,method),(4,uri),(10,username)]:
    p.AddAttribute(207,struct.pack('!BB',tag,len(value)+2)+value)
r=parse(p)
check('digest_subattribute_decode',r['Digest-User-Name'][0]==username and r['Digest-URI'][0]==uri)
check('digest_positive',r.checkDigestPassword(password))
check('digest_negative',not r.checkDigestPassword('wrong'))
p=packet.AcctPacket(id=8,secret='synthetic-shared-key',dict=D,User_Name='synthetic',Acct_Status_Type='Start')
raw=p.RequestPacket()
check('accounting_authenticator',packet.AcctPacket(packet=raw,secret=p.secret,dict=D).VerifyAcctRequest())
check('accounting_wrong_secret',not packet.AcctPacket(packet=raw,secret='wrong',dict=D).VerifyAcctRequest())
print(json.dumps(dict(total=len(results),passed=sum(x['status']=='PASS' for x in results)),sort_keys=True))
sys.exit(0 if all(x['status']=='PASS' for x in results) else 1)
