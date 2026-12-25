FROM alpine:3.25.0 AS system
ARG PROCESSOR
COPY programs /system/usr/share/tsynapse/programs
COPY web /system/usr/share/tsynapse/web
RUN mkdir -p /system/usr/bin /system/etc/ssl/certs /system/var/lib/tsynapse/files \
  && cp /etc/ssl/certs/ca-certificates.crt /system/etc/ssl/certs/ \
  && chmod -R u=rwX,go=rX /system \
  && chmod 755 "/system/usr/share/tsynapse/programs/tsyn-linux-$PROCESSOR" \
  && ln -s "../share/tsynapse/programs/tsyn-linux-$PROCESSOR" /system/usr/bin/tsyn \
  && chmod 700 /system/var/lib/tsynapse/files \
  && chown 10001:10001 /system/var/lib/tsynapse/files

FROM scratch
COPY --from=system /system /
ENV PATH=/usr/bin
ENV TSYN_LISTEN=tailscale:7420
ENV TSYN_FILES_DIR=/var/lib/tsynapse/files
ENV TSYN_CREDENTIALS_DIR=/etc/tsynapse/credentials
ENV TSYN_MAC_APPS_DIR=/etc/tsynapse/macos
ENV TSYN_PROGRAMS_DIR=/usr/share/tsynapse/programs
ENV TSYN_WEB_DIR=/usr/share/tsynapse/web
USER 10001:10001
ENTRYPOINT ["tsyn"]
CMD ["hub"]
