// Package observability exposes low-cardinality registry metrics.
package observability

import (
 "fmt"
 "io"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/state"
)
var states=[]string{"applying","started","failed","interrupted","unknown"}

// Write reports registry state only. "started" is not a readiness signal.
func Write(w io.Writer,records []state.Record)error{
 counts:=map[string]int{}
 for _,r:=range records{
 switch r.Status{case "applying","started","failed","interrupted":counts[r.Status]++;default:counts["unknown"]++}
 }
 if _,e:=fmt.Fprintln(w,"# HELP sah_registry_applications Number of applications by recorded deployment state.\n# TYPE sah_registry_applications gauge");e!=nil{return e}
 for _,s:=range states{
 if _,e:=fmt.Fprintf(w,"sah_registry_applications{state=%q} %d\n",s,counts[s]);e!=nil{return e}
 }
 return nil
}
