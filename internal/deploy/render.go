// Package deploy compiles a validated application into rootless Quadlets.
package deploy

import (
 "fmt"
 "strings"
 "github.com/nishanthkottapalli/NK-SDF-SAH-001/internal/manifest"
)

type Plan struct {
 Files map[string]string `json:"files"`
 Proxy string `json:"proxy"`
 Secrets []string `json:"requiredSecrets"`
 Service string `json:"service"`
}

func Render(a manifest.App) (Plan,error) {
 if err:=a.Validate();err!=nil{return Plan{},err}
 n:= "sah-"+a.Name
 p:=Plan{Files:map[string]string{},Service:n+"-app.service"}
 p.Files[n+"-frontend.network"]="[Network]\n"
 p.Files[n+"-backend.network"]="[Network]\nInternal=true\n"
 p.Files[n+"-files.volume"]="[Volume]\n"
 var dbDep,dbArgs string
 if a.Postgres {
 p.Secrets=[]string{n+"-db-admin",n+"-db-app"}
 p.Files[n+"-db.volume"]="[Volume]\n"
 p.Files[n+"-db.container"]=fmt.Sprintf(`[Unit]
Description=SAH PostgreSQL %s

[Container]
Image=docker.io/library/postgres:17
Network=%s-backend.network
NetworkAlias=database
Volume=%s-db.volume:/var/lib/postgresql/data
Secret=%s-db-admin,type=mount
Secret=%s-db-app,type=mount
Environment=POSTGRES_USER=sah_admin
Environment=POSTGRES_DB=postgres
Environment=POSTGRES_PASSWORD_FILE=/run/secrets/%s-db-admin
Volume=%%h/.config/sah/%s/init-db.sh:/docker-entrypoint-initdb.d/10-app.sh:ro
HealthCmd=pg_isready -h 127.0.0.1 -U sah_admin -d postgres
HealthInterval=10s
HealthRetries=3
HealthStartPeriod=30s
HealthOnFailure=kill
Notify=healthy
PodmanArgs=--memory=1g --cpus=1 --pids-limit=256

[Service]
Restart=on-failure
RestartSec=5
TimeoutStartSec=180
MemoryMax=1G
CPUQuota=100%%
TasksMax=256
`,n,n,n,n,n,n,n)
 p.Files["init-db.sh"]=fmt.Sprintf(`#!/bin/sh
set -eu
SAH_APP_PASSWORD="$(cat /run/secrets/%s-db-app)"
export SAH_APP_PASSWORD
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname postgres <<'SQL'
\getenv app_password SAH_APP_PASSWORD
CREATE ROLE sah_app LOGIN PASSWORD :'app_password';
CREATE DATABASE sah OWNER sah_app;
SQL
unset SAH_APP_PASSWORD
`,n)
 dbDep=fmt.Sprintf("Requires=%s-db.service\nAfter=%s-db.service\n",n,n)
 dbArgs=fmt.Sprintf("Network=%s-backend.network\nSecret=%s-db-app,type=mount\nEnvironment=DATABASE_HOST=database\nEnvironment=DATABASE_NAME=sah\nEnvironment=DATABASE_USER=sah_app\nEnvironment=DATABASE_PASSWORD_FILE=/run/secrets/%s-db-app\n",n,n,n)
 }
 p.Files[n+"-app.container"]=fmt.Sprintf(`[Unit]
Description=SAH application %s
%s
[Container]
Image=%s
Network=%s-frontend.network
%sVolume=%s-files.volume:/data
PublishPort=127.0.0.1:%d:%d
NoNewPrivileges=true
DropCapability=ALL
PodmanArgs=--memory=%dM --cpus=%s --pids-limit=%d

[Service]
Restart=always
RestartSec=5
TimeoutStartSec=180
MemoryMax=%dM
CPUQuota=%d%%
TasksMax=%d

[Install]
WantedBy=default.target
`,n,dbDep,a.Image,n,dbArgs,n,a.HostPort,a.Port,a.MemoryMiB,fmt.Sprintf("%.2f",float64(a.CPUQuotaPercent)/100),a.Pids,a.MemoryMiB,a.CPUQuotaPercent,a.Pids)
 p.Proxy=fmt.Sprintf(`# Install using the documented privileged ingress procedure.
server {
    listen 80;
    server_name %[1]s;
    location ^~ /.well-known/acme-challenge/ {
        root /var/lib/sah/acme;
    }
    location / { return 308 https://%[1]s$request_uri; }
}
server {
    listen 443 ssl;
    server_name %[1]s;
    ssl_certificate /etc/letsencrypt/live/%[1]s/fullchain.pem;
    ssl_certificate_key /etc/letsencrypt/live/%[1]s/privkey.pem;
    ssl_protocols TLSv1.2 TLSv1.3;
    location / {
        proxy_pass http://127.0.0.1:%[2]d;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $remote_addr;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
`,a.Domain,a.HostPort)
 return p,nil
}

func IsQuadlet(name string) bool {
 return strings.HasSuffix(name,".network") || strings.HasSuffix(name,".volume") || strings.HasSuffix(name,".container")
}
