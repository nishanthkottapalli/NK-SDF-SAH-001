// Package state persists the per-account deployment registry and operation log.
package state

import (
 "context"
 "database/sql"
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 _ "modernc.org/sqlite"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/manifest"
)

type Store struct { db *sql.DB }
type Record struct {
 Name string `json:"name"`
 Port int `json:"hostPort"`
 Status string `json:"status"`
}

func Open(path string) (*Store,error) {
 if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{return nil,e}
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_RDWR,0600);if e!=nil{return nil,e}
 if e=f.Close();e!=nil{return nil,e}
 db,e:=sql.Open("sqlite",path);if e!=nil{return nil,e}
 db.SetMaxOpenConns(1)
 s:=&Store{db:db}
 for _,q:=range []string{
 "PRAGMA journal_mode=WAL",
 "PRAGMA synchronous=FULL",
 "PRAGMA foreign_keys=ON",
 "PRAGMA busy_timeout=5000",
 "CREATE TABLE IF NOT EXISTS apps (name TEXT PRIMARY KEY, port INTEGER NOT NULL UNIQUE, manifest TEXT NOT NULL, status TEXT NOT NULL)",
 "CREATE TABLE IF NOT EXISTS operations (id INTEGER PRIMARY KEY, app TEXT NOT NULL REFERENCES apps(name), state TEXT NOT NULL, started_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP, finished_at TEXT)",
 } {if _,e=db.Exec(q);e!=nil{db.Close();return nil,e}}
 return s,nil
}
func (s *Store) Close() error {return s.db.Close()}

// Recover marks unfinished operations as interrupted. It does not assume
// that the external systemd side effects were rolled back.
func (s *Store) Recover(ctx context.Context) error {
 tx,e:=s.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 if _,e=tx.ExecContext(ctx,"UPDATE apps SET status='interrupted' WHERE status='applying'");e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"UPDATE operations SET state='interrupted', finished_at=CURRENT_TIMESTAMP WHERE state='applying'");e!=nil{return e}
 return tx.Commit()
}

func (s *Store) Begin(ctx context.Context,a manifest.App)(int64,error) {
 if e:=a.Validate();e!=nil{return 0,e}
 b,e:=json.Marshal(a);if e!=nil{return 0,e}
 tx,e:=s.db.BeginTx(ctx,nil);if e!=nil{return 0,e};defer tx.Rollback()
 var old string
 e=tx.QueryRowContext(ctx,"SELECT manifest FROM apps WHERE name=?",a.Name).Scan(&old)
 switch {
 case errors.Is(e,sql.ErrNoRows):
 _,e=tx.ExecContext(ctx,"INSERT INTO apps(name,port,manifest,status) VALUES(?,?,?,'applying')",a.Name,a.HostPort,string(b))
 case e!=nil:return 0,e
 case old!=string(b):return 0,fmt.Errorf("changed manifest requires release manager")
 default:_,e=tx.ExecContext(ctx,"UPDATE apps SET status='applying' WHERE name=? AND status!='applying'",a.Name)
 }
 if e!=nil{return 0,e}
 var active int
 if e=tx.QueryRowContext(ctx,"SELECT count(*) FROM operations WHERE app=? AND state='applying'",a.Name).Scan(&active);e!=nil{return 0,e}
 if active!=0{return 0,fmt.Errorf("deployment already in progress")}
 r,e:=tx.ExecContext(ctx,"INSERT INTO operations(app,state) VALUES(?,'applying')",a.Name);if e!=nil{return 0,e}
 id,e:=r.LastInsertId();if e!=nil{return 0,e}
 return id,tx.Commit()
}
func (s *Store) Finish(ctx context.Context,id int64,success bool) error {
 status:="failed";if success{status="started"}
 tx,e:=s.db.BeginTx(ctx,nil);if e!=nil{return e};defer tx.Rollback()
 var name string
 if e=tx.QueryRowContext(ctx,"SELECT app FROM operations WHERE id=? AND state='applying'",id).Scan(&name);e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"UPDATE operations SET state=?,finished_at=CURRENT_TIMESTAMP WHERE id=?",status,id);e!=nil{return e}
 if _,e=tx.ExecContext(ctx,"UPDATE apps SET status=? WHERE name=?",status,name);e!=nil{return e}
 return tx.Commit()
}
func (s *Store) List(ctx context.Context)([]Record,error) {
 rows,e:=s.db.QueryContext(ctx,"SELECT name,port,status FROM apps ORDER BY name");if e!=nil{return nil,e};defer rows.Close()
 out:=[]Record{}
 for rows.Next(){var r Record;if e=rows.Scan(&r.Name,&r.Port,&r.Status);e!=nil{return nil,e};out=append(out,r)}
 return out,rows.Err()
}
