package main
import(
 "context"
 "fmt"
 "os"
 "os/signal"
 "syscall"
 "time"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/backup"
)
func run(args []string)error{
 ctx,stop:=signal.NotifyContext(context.Background(),os.Interrupt,syscall.SIGTERM);defer stop()
 ctx,cancel:=context.WithTimeout(ctx,2*time.Hour);defer cancel()
 if len(args)==2&&args[0]=="postgres"{return backup.CapturePostgres(ctx,args[1])}
 if len(args)==3&&args[0]=="restore-files"{return backup.RestoreToEmpty(ctx,args[1],args[2])}
 return fmt.Errorf("usage: sah-backup postgres APP | restore-files SNAPSHOT_ID NEW_ABSOLUTE_DIRECTORY")
}
func main(){if e:=run(os.Args[1:]);e!=nil{fmt.Fprintln(os.Stderr,e);os.Exit(1)}}
