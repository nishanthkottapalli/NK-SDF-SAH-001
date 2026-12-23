package sandbox
import("strings";"testing")
func TestArgs(t *testing.T){
 img:="registry.example.test/runner@sha256:"+strings.Repeat("a",64)
 j:=Job{"job-1",img,256,50,32,20}
 a,e:=Args(j,map[string]bool{img:true});if e!=nil{t.Fatal(e)}
 s:=strings.Join(a," ")
 for _,want:=range []string{"--runtime=runsc","--network=none","--read-only","--pull=never","--timeout=20","--pids-limit=32","--cap-drop=ALL"}{if !strings.Contains(s,want){t.Fatal(want)}}
 for _,bad:=range []string{"--privileged","--volume","--env","--device"}{if strings.Contains(s,bad){t.Fatal(bad)}}
 if _,e:=Args(j,nil);e==nil{t.Fatal("unapproved image")}
 j.Image="localhost/runner:latest";if _,e:=Args(j,map[string]bool{j.Image:true});e==nil{t.Fatal("mutable image")}
}
