package sandbox

import (
 "fmt"
 "time"
)
type Lease struct {Token uint64; Until time.Time; Worker string}
func Claim(old Lease,worker string,now time.Time,ttl time.Duration)(Lease,error){
 if worker==""||ttl<=0||ttl>time.Hour{return Lease{},fmt.Errorf("invalid lease request")}
 if old.Worker!=""&&now.Before(old.Until){return Lease{},fmt.Errorf("job already claimed")}
 if old.Token==^uint64(0){return Lease{},fmt.Errorf("lease token exhausted")}
 return Lease{old.Token+1,now.Add(ttl),worker},nil
}
func (l Lease) Accept(worker string,token uint64,now time.Time)bool{
 return l.Worker!=""&&l.Worker==worker&&l.Token==token&&now.Before(l.Until)
}
