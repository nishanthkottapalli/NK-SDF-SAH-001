package main
import(
 "context"
 "encoding/json"
 "fmt"
 "os"
 "time"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/control"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/observability"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/state"
)
func run()error{
 home,e:=os.UserHomeDir();if e!=nil{return e}
 ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
 out,e:=control.Call(ctx,home,"Status","");if e!=nil{return e}
 var records []state.Record
 if e=json.Unmarshal([]byte(out),&records);e!=nil{return e}
 return observability.Write(os.Stdout,records)
}
func main(){if e:=run();e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
