package deploy

import (
 "strings"
 "testing"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/manifest"
)

func app() manifest.App {return manifest.App{APIVersion:"sah.nk/v1alpha1",Name:"test",Image:"localhost/test:1",Port:8080,HostPort:18001,Domain:"test.example.org",MemoryMiB:128,CPUQuotaPercent:50,Pids:64,Postgres:true}}
func TestRender(t *testing.T) {
 p,e:=Render(app());if e!=nil{t.Fatal(e)}
 db:=p.Files["sah-test-db.container"]
 if strings.Contains(db,"PublishPort") || !strings.Contains(db,"Network=sah-test-backend.network") {t.Fatal("database exposed or wrong network")}
 if !strings.Contains(p.Files["sah-test-backend.network"],"Internal=true"){t.Fatal("backend not internal")}
 a:=p.Files["sah-test-app.container"]
 for _,s:=range []string{"Requires=sah-test-db.service","PublishPort=127.0.0.1:18001:8080","NoNewPrivileges=true","MemoryMax=128M","Secret=sah-test-db-app,type=mount"}{
 if !strings.Contains(a,s){t.Errorf("missing %s",s)}
 }
 if strings.Contains(a,"db-admin"){t.Fatal("admin credential exposed to application")}
 if len(p.Secrets)!=2{t.Fatal("wrong secret count")}
 if !strings.Contains(p.Proxy,"ssl_certificate") {t.Fatal("missing tls config")}
}
func TestStateless(t *testing.T) {
 a:=app();a.Postgres=false;p,e:=Render(a);if e!=nil{t.Fatal(e)}
 if _,ok:=p.Files["sah-test-db.container"];ok || len(p.Secrets)!=0 {t.Fatal("unexpected DB")}
}
