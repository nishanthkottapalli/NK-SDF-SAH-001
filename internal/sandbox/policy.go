// Package sandbox builds a narrowly constrained invocation for a disposable
// gVisor job. Live execution is intentionally not enabled until qualification.
package sandbox

import (
 "fmt"
 "regexp"
 "strconv"
)
var digest=regexp.MustCompile("^[a-z0-9][a-z0-9./:_-]+@sha256:[a-f0-9]{64}$")
var jobID=regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,47}$")

type Job struct {
 ID string
 Image string
 MemoryMiB int
 CPUPercent int
 Pids int
 TimeoutSeconds int
}
func Args(j Job,allowlist map[string]bool)([]string,error){
 if !jobID.MatchString(j.ID)||!digest.MatchString(j.Image)||!allowlist[j.Image]{return nil,fmt.Errorf("unapproved job or image digest")}
 if j.MemoryMiB<64||j.MemoryMiB>1024||j.CPUPercent<1||j.CPUPercent>100||j.Pids<16||j.Pids>64||j.TimeoutSeconds<1||j.TimeoutSeconds>60{return nil,fmt.Errorf("invalid sandbox limits")}
 return []string{"--runtime=runsc","run","--pull=never","--rm","--name=sah-job-"+j.ID,"--network=none","--read-only","--cap-drop=ALL","--security-opt=no-new-privileges","--user=10001:10001","--memory="+strconv.Itoa(j.MemoryMiB)+"m","--cpus="+fmt.Sprintf("%.2f",float64(j.CPUPercent)/100),"--pids-limit="+strconv.Itoa(j.Pids),"--tmpfs=/tmp:rw,nosuid,nodev,noexec,size=64m","--timeout="+strconv.Itoa(j.TimeoutSeconds),j.Image},nil
}
