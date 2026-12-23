# OpenResty / ACME operator workflow (v0.1 development)

OpenResty is a dedicated host service. No Caddy dependency. Only the operator
can install proxy configs. Do not expose application high ports publicly.
Choose unique loopback ports per host; this initial installer does not
allocate them globally. Do not treat loopback binding as cross-account isolation.

1. Install OpenResty and Certbot using the supported distribution packages.
   Configure the service to include an operator-owned sites directory.
2. Set the domain's DNS to this host. Configure an HTTP-only server block
   with the validated server_name and:
   `location ^~ /.well-known/acme-challenge/ { root /var/lib/sah/acme; }`
3. Create the root-owned ACME webroot; validate with `openresty -t` and reload.
   Verify challenge reachability from an external client.
4. Issue using `sudo certbot certonly --webroot -w /var/lib/sah/acme -d YOUR_DOMAIN`
   (use ACME staging for testing, then production with a separate certificate).
5. Review the generated `~/.config/sah/sah-APP/openresty.conf`. Copy it to the
   root-owned included sites directory, replacing the HTTP-only block.
   Keep the previous config, run `openresty -t`, reload only if validation passes;
   otherwise restore the previous file.
6. Enable the distribution's Certbot renewal timer; install a root-owned
   deploy hook that runs `openresty -t && systemctl reload openresty`.
   Test renewal using `certbot renew --dry-run`. Verify external HTTPS.

This is an operator-assisted certificate flow, not yet automatic provisioning.
Do not grant an application user access to root-owned proxy configs or keys.
