
# SSO Openid connect

This __Go__ application is a __light__ OpenID Connect SSO, $\color{red}{\large{simple\ to\ configure}}$, and it is used to:

|Features| |
|---|---|
|* centralize login, logout <br>* connect to ldap directory (user info, password)<br>* embed static html,js,img<br>* thus, login & logout pages could be customized<br>* password renew management by mail/smtp<br>* ldap scheme configuration<br>* TODO second factor mail code, BrowserID, ..<br>* TODO multiples predefined ui-themes<br>* health checks<br>* in memory storage| ![wip](./openidc/oidc-ui/logo.png)|

## Build

With static libraries: 
- CGO_ENABLED=0 go build -o oidcsso.bin

Full update
- go get -u all
- go mod tidy

## Dependencies 

* Golang      ( Go Language development )
* Zitadel V3  ( Oauth2 OIDC library )
* Ldap V3 
* Yaml V4
* Jwt V3

## Test

Test with OpenIdConnect : Gitlab, Portainer-ce, Nextcloud, Forgejo, Zitadel Clients  
Test with Ldap : Openldap

## Install

/example
* oidcsso.bin : executable
* config.yml : configuration
* custom / certificates and key : for HTTPS clients, server
* option: openidc/oidc-ui / static css, img ... web pages
* note : on docker, mount volume for custom configuration files

## LDAP scheme managed

See Ldap section of configuration

## Custotomize UI

Customize openidc/oidc-ui/*  (simple html, css, js, img)
deploy .bin with this directory of customized static files
and Set parameter "embedui" to false in configuration   
( or rebuild bin )

## Http Endpoints

Depending on the config.yml configuration, the available endpoints are:

For OIDC tools
* login and renew page: https://pc.local/oidc/ui/login.html
* logout page: https://pc.local/oidc/ui/logout.html
* issuer: https://pc.local/oidc/
* authorization_endpoint: https://pc.local/oidc/authorize
* token_endpoint: https://pc.local/oidc/oauth/token
* introspection_endpoint: https://pc.local/oidc/oauth/introspect
* userinfo_endpoint: https://pc.local/oidc/userinfo
* revocation_endpoint: https://pc.local/oidc/revoke
* end_session_endpoint: https://pc.local/oidc/end_session
* jwks_uri: https://pc.local/oidc/keys
 
For supervision  : 
* https://pc.local/healthz/ready   (dump memory tables length on output)
* https://pc.local/healthz/live

# Configuration 

Into config.yml, localized into current workdir of processus

```yaml
### Configuration - Oidc SSO ###
logging: Info
logtime: false

 # Http Service 
server:
  listenip: 0.0.0.0
  port: 8095   
  protocol: http
  #certfile: custom/server-chain.crt
  #keyfile: custom/server.key
  usedurl: https://pc.local
  tokensecret: MonPrecieux 
  rootca: custom/rootCA.pem
  insecure: false

smtp:
  ident: mailpit
  password: mailpit
  host:  localhost   
  port:  1025
  # note: Auth SMTP Plain on StartTLS

ldap:
  baseurl:     "ldap://localhost:389"
  root:        "dc=ldap,dc=example,dc=org"
  # bind password : used only for renew password, else anonymous access
  bind:        "cn=admin,dc=ldap,dc=example,dc=org"
  password:    "admin123"
  users:
    search: "(&(objectClass=inetOrgPerson)(sn=%s))"
    searchmail: "(&(objectClass=inetOrgPerson)(mail=%s))"
    # 5 attributes in order: login is sn,  fullname is cn,  roles/profile is title
    fields: "uid|sn|cn|mail|title"   
    path:   "ou=users"
    scope:  Children   # Children ou BaseObject, SingleLevel, WholeSubtree      

# Openid connect
openidc: 
  # Serve as SSO oidc  on UsedUrl
  server:
    contextpath: /oidc        # sso api context
    ssouipath:   /oidc/ui     # sso ui context
    pagelogin :  /login.html  # sso login page
    pagelogout:  /logout.html # default  
    # Client list
    registered:
      - ident: agrements
        secret: amboise
        callback: https://pc.local/client/callback
        frontlogout: https://pc.local/client/logout
        postlogout:  https://pc.local/agrem/vue/home
      - ident: gitlab
        secret: MonPrecieux
        callback : "https://pc.local/gitlab/users/auth/openid_connect/callback"
        frontlogout: https://pc.local/gitlab/users/sign_out
      - ident: portainer
        secret: MonPortainer
        callback : "https://pc.local/portainer/"
        frontlogout: "https://pc.local/portainer/api/auth/logout"
      - ident: nextcloud
        frontlogout: "https://pc.local/nextcloud/index.php/apps/user_oidc/sls"
       
# Oidc Managed scopes and claims :
# scopes: openid, profile, email, role 
# claims: Subject, Email, PreferredUsername, Name, Roles

# A registered service without secret and callback ==> only logout is managed
```

## Environment variables

All parameters of config file can be overiden by env variable like :

SSO_XXX_YYY_ZZZ,   example : SSO_OPENIDC_SERVER_CONTEXTPATH = /auth
SSO_XXX_#_EEE      for #th element of list  

## /oidc/.well-known/openid-configuration

```json
 {
   "issuer": "https://pc.local/oidc/",
   "authorization_endpoint": "https://pc.local/oidc/authorize",
   "token_endpoint": "https://pc.local/oidc/oauth/token",
   "introspection_endpoint": "https://pc.local/oidc/oauth/introspect",
   "userinfo_endpoint": "https://pc.local/oidc/userinfo",
   "revocation_endpoint": "https://pc.local/oidc/revoke",
   "end_session_endpoint": "https://pc.local/oidc/end_session",
   "device_authorization_endpoint": "https://pc.local/oidc/device_authorization",
   "jwks_uri": "https://pc.local/oidc/keys",
   "scopes_supported": [
     "sub",
     "email",
     "preferred_username",
     "name",
     "roles"
   ],
   "response_types_supported": [
     "code",
     "id_token",
     "id_token token"
   ],
   "grant_types_supported": [
     "authorization_code",
     "implicit",
     "refresh_token",
     "client_credentials",
     "urn:ietf:params:oauth:grant-type:token-exchange",
     "urn:ietf:params:oauth:grant-type:jwt-bearer",
     "urn:ietf:params:oauth:grant-type:device_code"
   ],
   "subject_types_supported": [
     "public"
   ],
   "id_token_signing_alg_values_supported": [
     "RS256"
   ],
   "request_object_signing_alg_values_supported": [
     "RS256"
   ],
   "token_endpoint_auth_methods_supported": [
     "none",
     "client_secret_basic",
     "client_secret_post",
     "private_key_jwt"
   ],
   "token_endpoint_auth_signing_alg_values_supported": [
     "RS256"
   ],
   "revocation_endpoint_auth_methods_supported": [
     "none",
     "client_secret_basic",
     "client_secret_post",
     "private_key_jwt"
   ],
   "revocation_endpoint_auth_signing_alg_values_supported": [
     "RS256"
   ],
   "introspection_endpoint_auth_methods_supported": [
     "client_secret_basic",
     "private_key_jwt"
   ],
   "introspection_endpoint_auth_signing_alg_values_supported": [
     "RS256"
   ],
   "claims_supported": [
     "openid",
     "profile",
     "email",
     "role"
   ],
   "code_challenge_methods_supported": [
     "S256"
   ],
   "ui_locales_supported": [
     "fr"
   ],
   "request_parameter_supported": true,
   "request_uri_parameter_supported": false
 }
```
