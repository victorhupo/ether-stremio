# Imagem oficial do Ether com o programa trocado pela versão modificada.
ARG BASE
FROM ${BASE}
COPY --chmod=755 ether /usr/lib/ether/ether
# Procura packs de temporada em toda busca de episódio (0 desliga).
ENV ETHER_SEASON_PACKS=1
