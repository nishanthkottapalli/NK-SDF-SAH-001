package deploy

import (
 "bytes"
 "context"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "sort"
 "syscall"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/manifest"
)

// Install materialises only a new or unchanged deployment for the invoking
// non-root account. Updates are refused until a release transaction exists.
func Install(ctx context.Context, a manifest.App, home string) error {
 if os.Geteuid()==0 {return fmt.Errorf("run as dedicated non-root application account")}
 p,err:=Render(a);if err!=nil{return err}
 cfg:=filepath.Join(home,".config","sah")
 if err=os.MkdirAll(cfg,0700);err!=nil{return err}
 lock,err:=os.OpenFile(filepath.Join(cfg,"install.lock"),os.O_CREATE|os.O_RDWR,0600);if err!=nil{return err}
 defer lock.Close()
 if err=syscall.Flock(int(lock.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);err!=nil{return fmt.Errorf("another installation is active: %w",err)}
 defer syscall.Flock(int(lock.Fd()),syscall.LOCK_UN)
 for _,s:=range p.Secrets {
 if err=command(ctx,"podman","secret","inspect",s);err!=nil{return fmt.Errorf("required secret %s missing: %w",s,err)}
 }
 quadlets:=filepath.Join(home,".config","containers","systemd")
 appdir:=filepath.Join(cfg,"sah-"+a.Name)
 destinations:=map[string]string{filepath.Join(appdir,"openresty.conf"):p.Proxy}
 for k,v:=range p.Files {
 dir:=appdir;if IsQuadlet(k){dir=quadlets}
 destinations[filepath.Join(dir,k)]=v
 }
 if err=writeNew(destinations);err!=nil{return err}
 if err=command(ctx,"systemctl","--user","daemon-reload");err!=nil{return err}
 return command(ctx,"systemctl","--user","start",p.Service)
}

func command(ctx context.Context,name string,args ...string) error {
 cmd:=exec.CommandContext(ctx,name,args...)
 // Do not emit tool output for secret inspection or automatically log inputs.
 if name!="podman"{cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr}
 if err:=cmd.Run();err!=nil{return fmt.Errorf("%s failed: %w",name,err)}
 return nil
}

// writeNew performs a full collision check before writing; uses O_EXCL
// to refuse unexpected concurrent changes. A failed start retains files/data
// for diagnosis and retry; this is not yet a transactional release manager.
func writeNew(files map[string]string) error {
 keys:=make([]string,0,len(files));for k:=range files{keys=append(keys,k)};sort.Strings(keys)
 for _,k:=range keys {
 info,e:=os.Lstat(k)
 if os.IsNotExist(e){continue};if e!=nil{return e}
 if !info.Mode().IsRegular(){return fmt.Errorf("non-regular target: %s",k)}
 b,e:=os.ReadFile(k);if e!=nil{return e}
 if !bytes.Equal(b,[]byte(files[k])){return fmt.Errorf("refusing to replace existing configuration: %s",k)}
 }
 for _,k:=range keys {
 if e:=os.MkdirAll(filepath.Dir(k),0700);e!=nil{return e}
 mode:=os.FileMode(0600);if filepath.Base(k)=="init-db.sh"{mode=0644}
 f,e:=os.OpenFile(k,os.O_WRONLY|os.O_CREATE|os.O_EXCL,mode)
 if os.IsExist(e) {b,re:=os.ReadFile(k);if re==nil && bytes.Equal(b,[]byte(files[k])){continue};return fmt.Errorf("concurrent change: %s",k)}
 if e!=nil{return e}
 _,e=f.WriteString(files[k]);if e==nil{e=f.Sync()};ce:=f.Close();if e!=nil{return e};if ce!=nil{return ce}
 }
 return nil
}
