# Ubuntu container server 40 Mo
FROM docker.io/library/ubuntu:26.04

LABEL Author chdeul
LABEL version dec-2026

# Run as non root
RUN groupadd mysso && useradd -g mysso -d /app mysso
USER mysso

# application dir and bin
WORKDIR /app
COPY oidcsso.bin /app/oidcsso.bin

# ssl certificates, config yaml
# COPY custom     /app/custom  
COPY config_default.yml /app/config.yml
# RUN ls -al /app

# Possible volumes
# xxxxx:/app/config.yml \
# yyyyy:/app/custom \

# Possible ENV variables : override each config fields
# SSS_XXX_#_YYY   ex: SSO_OPENIDC_SERVER_CONTEXTPATH

EXPOSE 8095
CMD [ "/app/oidcsso.bin" ]
