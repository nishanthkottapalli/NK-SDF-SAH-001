package backup
import("context";"path/filepath";"testing")
func TestNames(t *testing.T){
 for _,n:=range []string{"","../bad","-flag","a-","hello world","A"}{if validApp(n){t.Fatal(n)}}
 if !validApp("koop-1"){t.Fatal("valid name")}
}
func TestRestoreRefusesUnsafeTarget(t *testing.T){
 if e:=RestoreToEmpty(context.Background(),"latest",filepath.Join(t.TempDir(),"restore"));e==nil{t.Fatal("mutable snapshot accepted")}
}
