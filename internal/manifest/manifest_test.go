package manifest

import (
 "strings"
 "testing"
)

func valid() App {return App{APIVersion:"sah.nk/v1alpha1",Name:"web",Image:"docker.io/library/nginx:1.27",Port:8080,HostPort:18001,Domain:"web.example.test",MemoryMiB:128,CPUQuotaPercent:100,Pids:64}}
func TestValidate(t *testing.T) {
 if err:=valid().Validate();err!=nil{t.Fatal(err)}
 cases:=[]func(*App){
 func(a *App){a.Name="../other"},
 func(a *App){a.Image="nginx\nPrivileged=true"},
 func(a *App){a.Domain="example.org; return 200"},
 func(a *App){a.Domain="example..org"},
 func(a *App){a.HostPort=443},
 func(a *App){a.MemoryMiB=0},
 func(a *App){a.CPUQuotaPercent=-1},
 }
 for i,f:=range cases {a:=valid();f(&a);if a.Validate()==nil{t.Errorf("case %d accepted",i)}}
}
func TestDecodeRejectsUnknownAndTrailing(t *testing.T) {
 for _,v:=range []string{`{"unknown":true}`,`{} {}`} {
 if _,err:=Decode(strings.NewReader(v));err==nil{t.Fatal("accepted invalid input")}
 }
}
