import unittest
from contract_inventory import calls,first_literal,inspect_python

class ContractInventoryTest(unittest.TestCase):
    def test_nested_and_multiline(self):
        s='self.checkArgs("one",\n "two", dict(a=[1,2]))'
        self.assertEqual(calls(s,"checkArgs"),[(1,'"one",\n "two", dict(a=[1,2])')])
    def test_rpc(self):
        s='class H(Handler):\n    def __init__(self):\n        Handler.__init__(self,"demo")\n        self.registerHandlerMethod("read")\n    def read(self,request):\n        request.checkArgs("id")\n        request.needAuthType(request.ADMIN)\n'
        r=inspect_python("core/demo.py","sha",s)[0]
        self.assertEqual(r["namespaces"],["demo"])
        self.assertEqual(r["definitions"][0]["checks"]["checkArgs"],['"id"'])
        self.assertEqual(r["definitions"][0]["line"],5)
    def test_permission(self):
        s='registerPerm("READ",Read)\nclass Read(Permission):\n    def init(self):\n        self.setDescription("""read stuff""")\n        self.addDependency("BASE")'
        r=inspect_python("core/admin/perms/READ.py","sha",s)[0]
        self.assertEqual(r["description"],["read stuff"])
        self.assertEqual(r["dependencies"],['"BASE"'])
    def test_dynamic_literal(self):
        self.assertIsNone(first_literal("variable,Class"))
    def test_extension(self):
        s='user_main.getUserPluginManager().register("quota",Quota,1)'
        self.assertEqual(inspect_python("core/user/plugins/q.py","sha",s)[0]["kind"],"user_extension")

if __name__=="__main__":
    unittest.main()
