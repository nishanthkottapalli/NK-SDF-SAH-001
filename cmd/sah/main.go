package main

import (
 "context"
 "encoding/json"
 "fmt"
 "os"
 "time"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/deploy"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/manifest"
)

func run(args []string) error {
 if len(args)==1 && args[0]=="version"{fmt.Println("v0.1.0-dev");return nil}
 if len(args)!=2{return fmt.Errorf("usage: sah {validate|plan|apply} application.json | sah version")}
 f,e:=os.Open(args[1]);if e!=nil{return e};defer f.Close()
 a,e:=manifest.Decode(f);if e!=nil{return e}
 switch args[0]{
 case "validate":fmt.Println("manifest valid");return nil
 case "plan":
 p,e:=deploy.Render(a);if e!=nil{return e};enc:=json.NewEncoder(os.Stdout);enc.SetIndent("","  ");return enc.Encode(p)
 case "apply":
 home,e:=os.UserHomeDir();if e!=nil{return e}
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Minute);defer cancel()
 return deploy.Install(ctx,a,home)
 default:return fmt.Errorf("unknown operation %q",args[0])
 }
}
func main(){if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
