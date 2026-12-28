# Imagem oficial do Ether com o programa trocado pela versão modificada.
ARG BASE
FROM ${BASE}
COPY --chmod=755 ether /usr/lib/ether/ether
