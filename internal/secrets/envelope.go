// Package secrets encrypts backup/export envelopes using age recipients.
// Only the ciphertext is written; private keys remain operator-controlled.
package secrets

import (
 "context"
 "fmt"
 "io"
 "os"
 "os/exec"
 "path/filepath"
 "regexp"
)
var recipientRE=regexp.MustCompile("^age1[0-9a-z]{58}$")

// EncryptFile creates a new immutable encrypted export. It refuses overwrite.
// Requires the external age executable and an X25519 recipient.
func EncryptFile(ctx context.Context,recipient,destination string,plaintext io.Reader) error {
 if !recipientRE.MatchString(recipient){return fmt.Errorf("invalid age X25519 recipient")}
 if !filepath.IsAbs(destination){return fmt.Errorf("destination must be absolute")}
 temp,e:=os.CreateTemp(filepath.Dir(destination),".sah-secret-*");if e!=nil{return e}
 defer os.Remove(temp.Name());defer temp.Close()
 cmd:=exec.CommandContext(ctx,"age","-r",recipient)
 cmd.Stdin=plaintext;cmd.Stdout=temp
 if e=cmd.Run();e!=nil{return fmt.Errorf("age encryption failed: %w",e)}
 if e=temp.Sync();e!=nil{return e}
 if e=temp.Close();e!=nil{return e}
 // Link is atomic and fails if the final path exists.
 if e=os.Link(temp.Name(),destination);e!=nil{return e}
 return nil
}
