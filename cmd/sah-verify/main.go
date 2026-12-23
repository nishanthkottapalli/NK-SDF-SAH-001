package main
import(
 "context"
 "fmt"
 "os"
 "os/signal"
 "syscall"
 "time"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/release"
)
func run(args []string)error{
 if len(args)!=2{return fmt.Errorf("usage: sah-verify IMAGE_AT_DIGEST ABSOLUTE_PUBLIC_KEY")}
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 ctx,cancel:=context.WithTimeout(ctx,10*time.Minute);defer cancel()
 return release.Verify(ctx,args[0],args[1])
}
func main(){if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
