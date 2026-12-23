// Package release verifies operator-approved immutable OCI image references.
// Verification is an explicit preflight, not yet an enforced deployment gate.
package release

import (
 "context"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
)
var reference=regexp.MustCompile("^[a-z0-9][a-z0-9./:_-]+@sha256:[a-f0-9]{64}$")
func Validate(ref,key string) error {
 if !reference.MatchString(ref){return fmt.Errorf("an immutable sha256 image reference is required")}
 if !filepath.IsAbs(key)||filepath.Clean(key)!=key{return fmt.Errorf("use an absolute local verification key path")}
 info,e:=os.Lstat(key);if e!=nil{return e}
 if !info.Mode().IsRegular()||info.Mode().Perm()&0022!=0{return fmt.Errorf("verification key must be a regular file, not group/world writable")}
 return nil
}

// Verify checks a signature with the operator's trusted public key, then
// runs Trivy against the exact reference. Errors fail the preflight.
func Verify(ctx context.Context, ref,key string) error {
 if e:=Validate(ref,key);e!=nil{return e}
 steps:=[][]string{
 {"cosign","verify","--key",key,ref},
 {"trivy","image","--exit-code","1","--severity","HIGH,CRITICAL","--scanners","vuln",ref},
 }
 for _,step:=range steps{
 cmd:=exec.CommandContext(ctx,step[0],step[1:]...)
 cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
 if e:=cmd.Run();e!=nil{return fmt.Errorf("%s preflight failed: %w",step[0],e)}
 }
 return nil
}
