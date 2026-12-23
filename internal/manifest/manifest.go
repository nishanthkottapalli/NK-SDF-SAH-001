// Package manifest defines the deliberately narrow first deployment contract.
package manifest

import (
 "encoding/json"
 "fmt"
 "io"
 "net"
 "regexp"
 "strings"
)

type App struct {
 APIVersion string `json:"apiVersion"`
 Name string `json:"name"`
 Image string `json:"image"`
 Port int `json:"port"`
 HostPort int `json:"hostPort"`
 Domain string `json:"domain"`
 MemoryMiB int `json:"memoryMiB"`
 CPUQuotaPercent int `json:"cpuQuotaPercent"`
 Pids int `json:"pids"`
 Postgres bool `json:"postgres"`
}

var nameRE = regexp.MustCompile("^[a-z][a-z0-9-]{0,29}$")
var imageRE = regexp.MustCompile("^[a-z0-9][a-z0-9./:_@-]{1,254}$")
var labelRE = regexp.MustCompile("^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$")

func DomainOK(s string) bool {
 if len(s)>253 || net.ParseIP(s)!=nil || !strings.Contains(s,".") {return false}
 for _, label := range strings.Split(s,".") {if !labelRE.MatchString(label) {return false}}
 return true
}

func Decode(r io.Reader) (App,error) {
 var a App
 d := json.NewDecoder(io.LimitReader(r, 1<<20))
 d.DisallowUnknownFields()
 if err:=d.Decode(&a);err!=nil{return a,err}
 var extra any
 if err:=d.Decode(&extra);err!=io.EOF{return a,fmt.Errorf("unexpected trailing data")}
 return a,a.Validate()
}

func (a App) Validate() error {
 switch {
 case a.APIVersion!="sah.nk/v1alpha1": return fmt.Errorf("unsupported apiVersion")
 case !nameRE.MatchString(a.Name) || strings.HasSuffix(a.Name,"-"): return fmt.Errorf("invalid application name")
 case !imageRE.MatchString(a.Image) || !strings.Contains(a.Image,"/") || !strings.ContainsAny(a.Image,":@") || strings.Contains(a.Image,".."): return fmt.Errorf("use explicit fully qualified image and tag or digest")
 case a.Port<1024 || a.Port>65535: return fmt.Errorf("container port must be 1024–65535")
 case a.HostPort<18000 || a.HostPort>18999: return fmt.Errorf("host port must be 18000–18999")
 case !DomainOK(a.Domain): return fmt.Errorf("invalid DNS name")
 case a.MemoryMiB<64 || a.MemoryMiB>65536: return fmt.Errorf("memoryMiB out of range")
 case a.CPUQuotaPercent<1 || a.CPUQuotaPercent>800: return fmt.Errorf("cpuQuotaPercent out of range")
 case a.Pids<16 || a.Pids>2048: return fmt.Errorf("pids out of range")
 }
 return nil
}
