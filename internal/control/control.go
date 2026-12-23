// Package control implements the private, per-account gRPC control plane.
package control

import (
 "context"
 "encoding/json"
 "fmt"
 "net"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "syscall"
 "time"

 "google.golang.org/grpc"
 "google.golang.org/grpc/codes"
 "google.golang.org/grpc/credentials/insecure"
 "google.golang.org/grpc/status"
 "google.golang.org/protobuf/types/known/wrapperspb"

 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/deploy"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/manifest"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/state"
)

type serverAPI interface {
 Apply(context.Context,*wrapperspb.StringValue)(*wrapperspb.StringValue,error)
 Status(context.Context,*wrapperspb.StringValue)(*wrapperspb.StringValue,error)
}
type Server struct {home string; store *state.Store; mu sync.Mutex}

func (s *Server) Apply(ctx context.Context, req *wrapperspb.StringValue)(*wrapperspb.StringValue,error) {
 a,e:=manifest.Decode(strings.NewReader(req.GetValue()));if e!=nil{return nil,status.Error(codes.InvalidArgument,e.Error())}
 s.mu.Lock();defer s.mu.Unlock()
 id,e:=s.store.Begin(ctx,a);if e!=nil{return nil,status.Error(codes.FailedPrecondition,e.Error())}
 opCtx,cancel:=context.WithTimeout(ctx,5*time.Minute);defer cancel()
 e=deploy.Install(opCtx,a,s.home)
 // Finalise even if the client disconnected. Crash recovery handles
 // interruption before this write.
 finalCtx,done:=context.WithTimeout(context.Background(),10*time.Second);defer done()
 if end:=s.store.Finish(finalCtx,id,e==nil);end!=nil{return nil,status.Error(codes.Internal,"operation journal finalisation failed")}
 if e!=nil{return nil,status.Error(codes.Internal,e.Error())}
 return wrapperspb.String("started"),nil
}

func (s *Server) Status(ctx context.Context,_ *wrapperspb.StringValue)(*wrapperspb.StringValue,error) {
 records,e:=s.store.List(ctx);if e!=nil{return nil,status.Error(codes.Internal,"registry query failed")}
 b,e:=json.Marshal(records);if e!=nil{return nil,status.Error(codes.Internal,"encode status failed")}
 return wrapperspb.String(string(b)),nil
}

func method(name string,call func(serverAPI,context.Context,*wrapperspb.StringValue)(*wrapperspb.StringValue,error)) grpc.MethodDesc {
 return grpc.MethodDesc{MethodName:name,Handler:func(srv any,ctx context.Context,dec func(any)error,i grpc.UnaryServerInterceptor)(any,error){
  req:=new(wrapperspb.StringValue);if e:=dec(req);e!=nil{return nil,e}
  handler:=func(ctx context.Context,r any)(any,error){return call(srv.(serverAPI),ctx,r.(*wrapperspb.StringValue))}
  if i==nil{return handler(ctx,req)}
  return i(ctx,req,&grpc.UnaryServerInfo{Server:srv,FullMethod:"/sah.v1.Control/"+name},handler)
 }}
}
func Socket(home string) string {return filepath.Join(home,".config","sah","control.sock")}
func Serve(ctx context.Context, home string) error {
 if os.Geteuid()==0{return fmt.Errorf("control plane must run as a dedicated non-root user")}
 dir:=filepath.Dir(Socket(home));if e:=os.MkdirAll(dir,0700);e!=nil{return e}
 if e:=os.Chmod(dir,0700);e!=nil{return e}
 lock,e:=os.OpenFile(filepath.Join(dir,"daemon.lock"),os.O_CREATE|os.O_RDWR,0600);if e!=nil{return e};defer lock.Close()
 if e=syscall.Flock(int(lock.Fd()),syscall.LOCK_EX|syscall.LOCK_NB);e!=nil{return fmt.Errorf("daemon already running")}
 defer syscall.Flock(int(lock.Fd()),syscall.LOCK_UN)
 socket:=Socket(home)
 if info,e:=os.Lstat(socket);e==nil{
 if info.Mode()&os.ModeSocket==0{return fmt.Errorf("refusing to remove non-socket")}
 if e=os.Remove(socket);e!=nil{return e}
 }else if !os.IsNotExist(e){return e}
 db,e:=state.Open(filepath.Join(dir,"state.db"));if e!=nil{return e};defer db.Close()
 if e=db.Recover(ctx);e!=nil{return e}
 l,e:=net.Listen("unix",socket);if e!=nil{return e};defer l.Close()
 if e=os.Chmod(socket,0600);e!=nil{return e}
 g:=grpc.NewServer(grpc.MaxRecvMsgSize(1<<20))
 g.RegisterService(&grpc.ServiceDesc{ServiceName:"sah.v1.Control",HandlerType:(*serverAPI)(nil),Methods:[]grpc.MethodDesc{
 method("Apply",serverAPI.Apply),method("Status",serverAPI.Status),
 }},&Server{home:home,store:db})
 go func(){<-ctx.Done();g.GracefulStop()}()
 return g.Serve(l)
}
func Call(ctx context.Context,home,methodName,body string)(string,error) {
 if methodName!="Apply"&&methodName!="Status"{return "",fmt.Errorf("invalid method")}
 conn,e:=grpc.NewClient("unix://"+Socket(home),grpc.WithTransportCredentials(insecure.NewCredentials()))
 if e!=nil{return "",e};defer conn.Close()
 out:=new(wrapperspb.StringValue)
 e=conn.Invoke(ctx,"/sah.v1.Control/"+methodName,wrapperspb.String(body),out)
 return out.GetValue(),e
}
