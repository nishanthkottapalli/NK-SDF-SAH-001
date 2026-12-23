package state

import (
 "context"
 "path/filepath"
 "testing"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/manifest"
)
func TestRegistry(t *testing.T){
 ctx:=context.Background()
 s,e:=Open(filepath.Join(t.TempDir(),"state.db"));if e!=nil{t.Fatal(e)};defer s.Close()
 a:=manifest.App{APIVersion:"sah.nk/v1alpha1",Name:"alpha",Image:"localhost/app:1",Port:8080,HostPort:18001,Domain:"alpha.example.test",MemoryMiB:128,CPUQuotaPercent:100,Pids:64}
 id,e:=s.Begin(ctx,a);if e!=nil{t.Fatal(e)}
 if _,e=s.Begin(ctx,a);e==nil{t.Fatal("concurrent operation allowed")}
 if e=s.Finish(ctx,id,true);e!=nil{t.Fatal(e)}
 a.Name="beta";if _,e=s.Begin(ctx,a);e==nil{t.Fatal("duplicate port accepted")}
 a.Name="alpha";a.Image="localhost/app:2";if _,e=s.Begin(ctx,a);e==nil{t.Fatal("unsafe update accepted")}
 a.Image="localhost/app:1";if _,e=s.Begin(ctx,a);e!=nil{t.Fatal(e)}
 if e=s.Recover(ctx);e!=nil{t.Fatal(e)}
 rows,e:=s.List(ctx);if e!=nil||len(rows)!=1||rows[0].Status!="interrupted"{t.Fatalf("bad recovery %v %v",rows,e)}
}
