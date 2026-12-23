// Package policy checks conservative host resource reservations.
// A successful decision is not proof of kernel quota enforcement.
package policy

import (
 "fmt"
 "math"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/manifest"
)

type Budget struct {
 MemoryMiB int64
 CPUPercent int64
 Pids int64
}
type Reservation struct {
 Name string
 Resources Budget
}
func positive(b Budget) bool {return b.MemoryMiB>=0 && b.CPUPercent>=0 && b.Pids>=0}
func add(a,b Budget)(Budget,error){
 if !positive(a)||!positive(b)||a.MemoryMiB>math.MaxInt64-b.MemoryMiB||a.CPUPercent>math.MaxInt64-b.CPUPercent||a.Pids>math.MaxInt64-b.Pids{return Budget{},fmt.Errorf("invalid or overflowing resource budget")}
 return Budget{a.MemoryMiB+b.MemoryMiB,a.CPUPercent+b.CPUPercent,a.Pids+b.Pids},nil
}
func FromApp(a manifest.App)(Reservation,error){
 if err:=a.Validate();err!=nil{return Reservation{},err}
 b:=Budget{int64(a.MemoryMiB),int64(a.CPUQuotaPercent),int64(a.Pids)}
 if a.Postgres{var e error;b,e=add(b,Budget{1024,100,256});if e!=nil{return Reservation{},e}}
 return Reservation{a.Name,b},nil
}
func Admit(host,reserve Budget,existing []Reservation,candidate Reservation) error {
 if !positive(host)||host.MemoryMiB==0||host.CPUPercent==0||host.Pids==0{return fmt.Errorf("invalid host capacity")}
 seen:=map[string]bool{}
 total:=reserve
 for _,r:=range append(append([]Reservation{},existing...),candidate){
 if r.Name==""||seen[r.Name]||!positive(r.Resources)||r.Resources.MemoryMiB==0||r.Resources.CPUPercent==0||r.Resources.Pids==0{return fmt.Errorf("invalid or duplicate reservation")}
 seen[r.Name]=true
 var e error;total,e=add(total,r.Resources);if e!=nil{return e}
 }
 if total.MemoryMiB>host.MemoryMiB || total.CPUPercent>host.CPUPercent || total.Pids>host.Pids{return fmt.Errorf("host resource budget exceeded")}
 return nil
}
