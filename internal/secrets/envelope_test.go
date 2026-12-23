package secrets
import("context";"path/filepath";"strings";"testing")
func TestInvalidRecipient(t *testing.T){
 if e:=EncryptFile(context.Background(),"--help",filepath.Join(t.TempDir(),"secret.age"),strings.NewReader("secret"));e==nil{t.Fatal("invalid recipient accepted")}
}
