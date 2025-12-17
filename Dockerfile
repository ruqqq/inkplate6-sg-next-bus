ARG BUILD_FROM=homeassistant/armv7-base:latest
FROM $BUILD_FROM

ENV LANG=C.UTF-8

# Copy data for add-on
COPY inkplate6-sg-next-bus /
COPY *.ttf /
COPY --chmod=755 run.sh /

CMD [ "/run.sh" ]
