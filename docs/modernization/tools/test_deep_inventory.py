import unittest
from deep_inventory import split_sql,schema,ui,methods
class Audit(unittest.TestCase):
 def test_sql(self):
    self.assertEqual(split_sql("a numeric(12,2), b text default 'x,y', primary key(a,b)"),["a numeric(12,2)","b text default 'x,y'","primary key(a,b)"])
 def test_schema(self):
    r=schema("create table a (id int, value numeric(12,2), primary key(id));")[0]
    self.assertEqual([x["name"] for x in r["columns"]],["id","value"])
    self.assertEqual(r["constraints"],["primary key(id)"])
 def test_ui(self):
    r=ui('<input type=text name=foo><select name="bar"></select>{html_options name="baz"}')
    self.assertEqual([x["name"] for x in r["html"]],["foo","bar"])
    self.assertEqual(r["smarty"][0]["name"],"baz")
 def test_methods(self): self.assertEqual(methods("  def a():\n    pass\n  def a():\n    pass"),["a"])
if __name__=="__main__": unittest.main()
