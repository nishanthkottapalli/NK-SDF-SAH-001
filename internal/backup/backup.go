// Package backup provides a deliberately scoped, encrypted logical backup path.
// It does not claim application-wide consistency or physical/PITR recovery.
package backup

import (
 "context"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
)
var appName=regexp.MustCompile("^[a-z][a-z0-9-]{0,29}$")
func validApp(name string)bool{return appName.MatchString(name)&&name[len(name)-1]!='-'}

// CapturePostgres stages a complete dump before committing a restic snapshot.
// The operator configures RESTIC_REPOSITORY and credentials externally. The
// staging directory is mode 0700; dump files are mode 0600 and removed on exit.
// The host requires sufficient local free space and an encrypted staging disk.
func CapturePostgres(ctx context.Context, name string) error {
 if !validApp(name){return fmt.Errorf("invalid application name")}
 if os.Getenv("RESTIC_REPOSITORY")==""{return fmt.Errorf("configure RESTIC_REPOSITORY")}
 if os.Geteuid()==0{return fmt.Errorf("run under the project account")}
 dir,e:=os.MkdirTemp("","sah-backup-");if e!=nil{return e};defer os.RemoveAll(dir)
 container:="systemd-sah-"+name+"-db"
 if e=dump(ctx,filepath.Join(dir,"database.dump"),container,"pg_dump","-U","sah_admin","-d","sah","--format=custom");e!=nil{return e}
 if e=dump(ctx,filepath.Join(dir,"roles.sql"),container,"pg_dumpall","-U","sah_admin","--globals-only");e!=nil{return e}
 // A failed dump never invokes restic. This backup does not capture files
 // in a database-consistent application checkpoint.
 cmd:=exec.CommandContext(ctx,"restic","backup","--tag","sah-"+name,"--tag","postgres-logical",".")
 cmd.Dir=dir;cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
 if e=cmd.Run();e!=nil{return fmt.Errorf("restic backup failed: %w",e)}
 return nil
}
func dump(ctx context.Context,path,container string,args ...string)error{
 f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e}
 defer f.Close()
 cmd:=exec.CommandContext(ctx,"podman",append([]string{"exec",container},args...)...)
 cmd.Stdout=f;cmd.Stderr=os.Stderr
 if e=cmd.Run();e!=nil{return fmt.Errorf("database dump failed: %w",e)}
 if e=f.Sync();e!=nil{return e}
 return f.Close()
}

// RestoreToEmpty retrieves a specific snapshot to a NEW directory. It never
// overwrites a live PostgreSQL instance or executes restored SQL.
func RestoreToEmpty(ctx context.Context,id,target string)error{
 if !regexp.MustCompile("^[a-f0-9]{64}$").MatchString(id){return fmt.Errorf("use exact snapshot ID")}
 if !filepath.IsAbs(target)||filepath.Clean(target)!=target||target=="/"{return fmt.Errorf("use a new absolute target directory")}
 if os.Getenv("RESTIC_REPOSITORY")==""{return fmt.Errorf("configure RESTIC_REPOSITORY")}
 if e:=os.Mkdir(target,0700);e!=nil{return e}
 cmd:=exec.CommandContext(ctx,"restic","restore",id,"--target",target,"--verify")
 cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
 if e:=cmd.Run();e!=nil{return fmt.Errorf("restore incomplete; inspect isolated target: %w",e)}
 return nil
}
