package deploy

import (
 "os"
 "path/filepath"
 "testing"
)
func TestWriteNewIdempotent(t *testing.T){
 root:=t.TempDir();path:=filepath.Join(root,"file")
 if e:=writeNew(map[string]string{path:"one"});e!=nil{t.Fatal(e)}
 if e:=writeNew(map[string]string{path:"one"});e!=nil{t.Fatal(e)}
 other:=filepath.Join(root,"other")
 if e:=writeNew(map[string]string{path:"changed",other:"new"});e==nil{t.Fatal("overwrite accepted")}
 if _,e:=os.Stat(other);!os.IsNotExist(e){t.Fatal("wrote despite conflict")}
 b,e:=os.ReadFile(path);if e!=nil||string(b)!="one"{t.Fatal("original lost")}
}
