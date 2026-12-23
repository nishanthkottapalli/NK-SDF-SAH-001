package sandbox
import("testing";"time")
func TestFencing(t *testing.T){
 now:=time.Unix(10,0)
 first,e:=Claim(Lease{},"a",now,time.Second);if e!=nil{t.Fatal(e)}
 if _,e=Claim(first,"b",now,time.Second);e==nil{t.Fatal("double claim")}
 second,e:=Claim(first,"b",now.Add(time.Second),time.Second);if e!=nil{t.Fatal(e)}
 if second.Accept("a",first.Token,now.Add(time.Second)){t.Fatal("stale completion accepted")}
 if !second.Accept("b",second.Token,now.Add(time.Second)){t.Fatal("valid completion rejected")}
}
