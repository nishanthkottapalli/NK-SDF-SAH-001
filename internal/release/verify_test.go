package release
import("os";"path/filepath";"strings";"testing")
func TestValidate(t *testing.T){
 p:=filepath.Join(t.TempDir(),"cosign.pub")
 if e:=os.WriteFile(p,[]byte("fixture"),0600);e!=nil{t.Fatal(e)}
 ref:="registry.example.test/app@sha256:"+strings.Repeat("a",64)
 if e:=Validate(ref,p);e!=nil{t.Fatal(e)}
 if e:=Validate("registry.example.test/app:latest",p);e==nil{t.Fatal("mutable tag accepted")}
 if e:=os.Chmod(p,0666);e!=nil{t.Fatal(e)}
 if e:=Validate(ref,p);e==nil{t.Fatal("writable key accepted")}
}
