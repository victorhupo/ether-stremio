# Serviço de voz do narrador: fala frases curtas com uma voz clonada, só com o processador.
FROM ubuntu:24.04 AS motor
RUN apt-get update && apt-get install -y --no-install-recommends \
    build-essential libopenblas-dev git ca-certificates && rm -rf /var/lib/apt/lists/*
ARG MOTOR=ef339be58a778b062e1c14382347964552eae007
WORKDIR /app
# O motor avisa o progresso a cada 50 quadros (4 segundos de fala); aqui, a cada 5.
RUN git init -q . \
    && git remote add origin https://github.com/gabriele-mastrapasqua/qwen3-tts.git \
    && git fetch -q --depth 1 origin "$MOTOR" && git checkout -q FETCH_HEAD \
    && grep -c 'frame % 50 == 0' qwen_tts.c | grep -qx 1 \
    && sed -i 's/frame % 50 == 0/frame % 5 == 0/' qwen_tts.c \
    && make blas SIMD=portable -j"$(nproc)" && ./qwen_tts --caps

FROM golang:1.25 AS servico
WORKDIR /src
COPY go.mod *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /voz .

FROM ubuntu:24.04
RUN apt-get update && apt-get install -y --no-install-recommends libopenblas0-pthread libgomp1 ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /modelo && chown 1000:1000 /modelo
WORKDIR /app
COPY --from=motor /app/qwen_tts /app/LICENSE ./
COPY --from=motor /app/presets/steer/emotion ./presets/steer/emotion
COPY --from=servico /voz /usr/local/bin/voz
USER 1000:1000
VOLUME /modelo
EXPOSE 8090
HEALTHCHECK --interval=30s --timeout=6s --start-period=10s CMD ["voz", "healthcheck"]
ENTRYPOINT ["voz"]
