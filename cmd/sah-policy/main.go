// Offline admission check. Not yet enforced by the main deployment RPC.
package main
import(
 "encoding/json"
 "fmt"
 "os"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/policy"
)
func run()error{
 var x struct{Host policy.Budget; Reserve policy.Budget; Existing []policy.Reservation; Candidate policy.Reservation}
 d:=json.NewDecoder(os.Stdin);d.DisallowUnknownFields()
 if e:=d.Decode(&x);e!=nil{return e}
 if e:=policy.Admit(x.Host,x.Reserve,x.Existing,x.Candidate);e!=nil{return e}
 fmt.Println("reservation fits declared budget; runtime enforcement must be verified")
 return nil
}
func main(){if e:=run();e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
