package observability
import("bytes";"strings";"testing";"github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/state")
func TestMetrics(t *testing.T){
 var b bytes.Buffer
 if e:=Write(&b,[]state.Record{{Name:"private-app",Status:"started"},{Name:"private-db",Status:"unexpected"}});e!=nil{t.Fatal(e)}
 s:=b.String()
 if strings.Contains(s,"private")||!strings.Contains(s,`state="started"} 1`)||!strings.Contains(s,`state="unknown"} 1`){t.Fatal(s)}
}
