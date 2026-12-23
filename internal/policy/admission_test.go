package policy

import (
 "math"
 "testing"
)
func TestAdmission(t *testing.T){
 h:=Budget{4096,400,1024};r:=Budget{1024,100,128}
 a:=Reservation{"a",Budget{2048,100,128}}
 if e:=Admit(h,r,nil,a);e!=nil{t.Fatal(e)}
 if e:=Admit(h,r,[]Reservation{a},Reservation{"b",Budget{2048,100,128}});e==nil{t.Fatal("overcommit accepted")}
 if e:=Admit(h,r,[]Reservation{a},a);e==nil{t.Fatal("duplicate accepted")}
 if e:=Admit(h,r,nil,Reservation{"x",Budget{math.MaxInt64,100,128}});e==nil{t.Fatal("overflow accepted")}
 if e:=Admit(h,r,nil,Reservation{"x",Budget{-1,100,128}});e==nil{t.Fatal("negative accepted")}
}
