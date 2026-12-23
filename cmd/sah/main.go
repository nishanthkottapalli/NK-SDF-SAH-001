package main

import (
 "context"
 "encoding/json"
 "fmt"
 "os"
 "os/signal"
 "syscall"
 "time"

 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/control"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/deploy"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/manifest"
)
func run(args []string) error {
 home,e:=os.UserHomeDir();if e!=nil{return e}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 if len(args)==1{
 switch args[0]{
 case "version":fmt.Println("v0.1.0-dev");return nil
 case "serve":return control.Serve(ctx,home)
 case "status":
 callCtx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 out,e:=control.Call(callCtx,home,"Status","");if e==nil{fmt.Println(out)};return e
 }
 }
 if len(args)!=2{return fmt.Errorf("usage: sah {validate|plan|apply} application.json | sah {serve|status|version}")}
 f,e:=os.Open(args[1]);if e!=nil{return e};defer f.Close()
 a,e:=manifest.Decode(f);if e!=nil{return e}
 switch args[0]{
 case "validate":fmt.Println("manifest valid");return nil
 case "plan":
 p,e:=deploy.Render(a);if e!=nil{return e};enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");return enc.Encode(p)
 case "apply":
 b,e:=json.Marshal(a);if e!=nil{return e}
 callCtx,cancel:=context.WithTimeout(ctx,6*time.Minute);defer cancel()
 out,e:=control.Call(callCtx,home,"Apply",string(b));if e==nil{fmt.Println(out)};return e
 default:return fmt.Errorf("unknown operation %q",args[0])
 }
}
func main(){if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
