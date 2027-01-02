# ether-stremio

[Ether](https://github.com/braedonsaunders/ether) com algumas mudanças: no Stremio e em apps compatíveis, aparecem **todos os lançamentos aceitos pelo seu perfil de qualidade**, e não só o "Auto". Os **canais ao vivo** também aparecem. O nome do addon passa a ser o do servidor (Settings → Server). O resto do Ether fica igual.

Projeto não oficial, sem vínculo com o autor do Ether. Não relate a ele problemas desta versão.

## Usar

```yaml
image: ghcr.io/victorhupo/ether-stremio:latest
environment:
  ETHER_TMDB_API_KEY: "sua chave"
```

As imagens oficiais trazem uma chave do TMDB; esta não traz. Crie a sua, gratuita, em <https://www.themoviedb.org/settings/api>. O TheTVDB também precisa de chave própria (`ETHER_TVDB_API_KEY`), se você usar essa fonte.

## Opções

| Variável | O que faz | Padrão |
|---|---|---|
| `ETHER_STREMIO_MAX` | Máximo de lançamentos na lista (até 120). `0` volta ao comportamento original | `60` |
| `ETHER_STREMIO_ORDER` | Expressões regulares separadas por `;;`. O que combina com a primeira aparece antes, depois a segunda, e assim por diante | vazio |
| `ETHER_STREMIO_HIDE` | Expressão regular do que não deve aparecer | vazio |

Dentro de cada grupo vale a ordem do próprio Ether. No arquivo da stack, escreva `$$` no lugar de `$`.

## Formato

Os textos seguem o estilo do AIOStreams:

```text
2160p 🇬🇧🇮🇹
Ether

BluRay · DV · 62.5 GB · 10d
Atmos TrueHD 7.1 · GROUP
Movie.Title.2023.2160p.BluRay.HEVC.DV.TrueHD.Atmos.7.1.iTA.ENG-G…
```

Português aparece sempre com a bandeira do Brasil. Para mudar o formato, edite `patch/streamlist/format.go`.

## Buscas no indexador

Ao abrir um título que ainda não foi buscado, o Ether faz uma busca e a lista espera até 18 segundos por ela. Se demorar mais, a busca continua e a lista aparece na próxima vez que você abrir. Cada título é buscado no máximo uma vez a cada 10 minutos, dentro da parte da cota diária que o Ether reserva para páginas de detalhes (15%).

## Packs de temporada

O Ether toca um episódio de dentro do pack, mas só procura packs quando não acha nenhum episódio avulso. Nesta versão, toda busca de episódio nos indexadores Usenet também pede os packs da temporada, com até duas consultas a mais. A resposta vale para os outros episódios da temporada enquanto estiver no cache. Assim, o "Auto" também pode escolher um pack, conforme as regras do seu perfil, e os canais e outras buscas de segundo plano encontram séries que só existem em pack. `ETHER_SEASON_PACKS=0` limita isso à lista do Stremio. Na lista, o tamanho de um pack é o da temporada inteira.

## Canais ao vivo

O addon ganha o catálogo "Canais ao vivo", do tipo TV, com os canais que a sua conta pode ver no Ether, os grupos como filtro e o programa do momento. Canais protegidos por PIN não aparecem. Instale o addon de novo para o catálogo aparecer.

Cada canal traz dois links. O primeiro é contínuo. O segundo, em HLS, serve para players que não abrem o primeiro, mas é interrompido depois de uma hora; aí basta abrir o canal de novo. No Stremio Web só há o HLS.

Ao abrir um canal próprio, o Ether só aceita arquivos de até 10000 kbps (20000 com placa de vídeo), antes de olhar o idioma. Por isso, um episódio dublado maior perdia para um menor em inglês. Nesta versão o limite é 30000 kbps, perto de 3,6 GiB em um episódio de 23 minutos. O limite vale para todas as tentativas: se um arquivo falhar, o próximo também pode ter até 30000 kbps. De um pack, conta só o arquivo do episódio, e ele disputa em igualdade com os episódios avulsos: antes, perdia para qualquer avulso que coubesse no limite. Se o arquivo travar, o Ether tenta outro.

Com "Video transcoding" desligado, o Ether original recusa arquivos 1080p em um canal de 720p, embora o painel diga que a TV ao vivo não é afetada. Nesta versão, os canais ignoram essa opção; ela continua valendo para filmes e séries.

Nos canais próprios, o guia e os gráficos mostram o nome da série como título, com a temporada e o nome do episódio ao lado, também no aviso do próximo programa. O Ether original mostra só o nome do episódio. Os canais já criados mudam sozinhos.

A Tarja inferior toca no canal com as animações e o vídeo da cena; no Ether original, vira uma imagem parada e sem o vídeo. Ela aparece no começo e na metade de cada programa, durante o tempo definido na cena. As imagens são preparadas antes de cada exibição e saem da memória depois. Se não ficarem prontas a tempo, a tarja aparece parada, como antes. O logo de canto some enquanto ela está na tela e volta quando ela sai; no Ether original, os dois aparecem juntos. 

O vídeo de uma cena pode perder uma cor de fundo (chroma key), em qualquer cena. Na cena, em vídeo, ligue "Remover uma cor de fundo", escolha a cor no seletor ou com o conta-gotas, clicando numa imagem do vídeo, e ajuste a intensidade: mais alta tira também sombras e cores parecidas. Sem escolher, a cor é verde, com intensidade 50%. Branco, preto e cinza também servem. Na Tarja inferior, onde estava a cor aparece o programa. Nas outras cenas, que ocupam a tela toda, aparece o fundo da cena: as camadas de baixo que cobrem a tela inteira, como uma cor, uma imagem ou a arte do próximo programa; as outras ficam na frente do vídeo. Sem nenhuma, o fundo é preto. O Logo de canto é uma imagem parada no canal, por isso não mostra vídeo. Uma cena com a arte do programa atrás do vídeo é preparada de novo para cada programa.

No editor de estilos, o vídeo de fundo fica atrás dos textos e continua visível em "Reproduzir cena" e na sequência. Os menus dessa área não saem mais da janela.

Um texto ou outra camada com "Mesclagem" se mistura com o programa, na Tarja inferior, ou com o vídeo de fundo da cena; o editor mostra o mesmo resultado. No Ether original, ela só se mistura com as outras camadas, e o vídeo some do canal quando a cena não pode ser preparada antes. Uma tarja que cobre mais de um quarto da tela toca sem a mistura com o programa. Se a mistura for lenta demais para o servidor numa cena de tela cheia, ela é desligada durante a exibição. "Clarear" e "Diferença" saíram da lista, porque o Ether recusa salvar um estilo que as use.

Nos vínculos de dados há também o programa depois do próximo: título, horário, pôster e fundo (`later.title`, `later.time`, `later.poster`, `later.backdrop`). Assim dá para montar um cartão "agora, a seguir, mais tarde".

Ao abrir um canal, o Ether mostra a cena "A seguir" enquanto o programa carrega, com os textos parados num instante só. Aqui, uma cena com vídeo ou narração segue a própria linha do tempo também nessa hora, e recomeça se a espera durar mais que ela. As outras continuam com o título parado.

Uma fonte enviada por você aparece nos textos do editor; no Ether original, a tela mostrava Noto Sans no lugar dela. No canal, se faltar uma letra na fonte, só essa letra usa Noto Sans, e não o texto inteiro.

No editor, os textos são blocos: as alças mudam o tamanho do bloco, e a letra aumenta ou diminui para caber nele em uma linha, seja qual for o título. A altura do bloco é o maior tamanho da letra. Para um texto longo, ligue "Quebrar linha": o bloco usa até três linhas quando a letra fica maior assim, e "Linhas máx." muda esse limite. No Ether original, as alças esticam o texto do momento, e um título maior passa do limite. Um texto antigo vira bloco quando você puxa uma alça, muda a largura ou a altura, ou escolhe "Bloco de texto" em "Ajuste". O Ether original não abre um estilo que tenha blocos.

Uma imagem entra inteira no editor, com as proporções dela, e as alças aumentam ou diminuem a caixa junto com a imagem. No Ether original, a caixa tem sempre 400×200 e corta o resto. Uma imagem antiga deixa de ser cortada quando você puxa uma alça ou escolhe "Conter" em "Ajuste". "Preencher" continua preenchendo a caixa e cortando a sobra.

Uma cena "Logo de canto" com imagem ou texto próprio vai ao ar como foi desenhada, parada. O Ether original a troca pela logo do estilo ou pelo nome do canal. Um endereço em "URL do logotipo" do canal também vale para a logo de canto.

No Ether original, o vídeo de fundo de uma cena sai sempre mudo. Aqui ele ganha a opção "Som do vídeo", desligada por padrão. Um vídeo em "Substituir cena" continua sempre com som, e o da tarja inferior, sempre mudo.

## Abertura do bloco

Cada bloco da programação pode ter uma abertura. Ao editar o bloco, escolha em "Abertura do bloco" um vídeo da Biblioteca, de até 30 segundos. Ele toca inteiro, com o próprio som, quando o bloco começa, e o primeiro episódio vem logo depois. O bloco termina na mesma hora. Um bloco sem vídeo escolhido começa direto no episódio.

A abertura aparece na linha do tempo da programação, mas não no guia. Se um horário fixo interrompe o bloco, ela não toca de novo na volta. O vídeo é preparado quando você salva o canal. Um vídeo em uso não pode ser apagado da Biblioteca, e uma nova versão dele vale também para os blocos.

## Vídeo como camada

Nas cenas de tela cheia, um vídeo inserido pelo botão "Vídeo" vira uma camada: aparece na lista de camadas, muda de tamanho e de lugar como uma imagem, e o que fica abaixo dele (imagens, textos, o pôster ou a arte do programa) aparece atrás. Com a camada selecionada, o painel direito tem o encaixe, o ponto de início, o som e a cor a remover. Um vídeo que já era o fundo da cena continua como estava e ganha o botão "Transformar em camada". Cabem até 4 vídeos por cena. Cenas com vídeo em camada são preparadas em 720p, ou em 360p se o servidor demorar demais. A Tarja inferior continua com o vídeo de fundo.

Um vídeo WebM (VP9 ou VP8) com transparência não precisa de chroma: numa camada, o que está abaixo aparece atrás dele; na Tarja inferior, aparece o programa. Ele continua transparente quando você corta um pedaço na Biblioteca. Como fundo de uma cena de tela cheia, a transparência não vale; use "Transformar em camada". O limite é de 32 MB por arquivo, e um MOV com transparência não aparece no editor.

## Trecho do programa

Em **Dados ao vivo**, nas cenas de tela cheia, há uma camada com um trecho em vídeo do programa atual, do próximo ou do que vem depois do próximo. Ela muda de tamanho, de lugar e de ordem como qualquer outra. O trecho não tem som e dura o que a camada ocupa na linha do tempo, até 30 segundos; só esse pedaço do arquivo é baixado, a cerca de 30% do programa (ou em outro ponto, se ali a imagem estiver escura ou parada).

- **Episódio:** tenta o próprio episódio, depois outro da mesma temporada, depois outro da mesma série.
- **Filme:** só o próprio filme.
- **Sem trecho:** aparece o pôster ou o plano de fundo, como estiver escolhido no painel direito. Se um dos dois faltar, entra o outro.

Os trechos são preparados até 1 hora antes, um por vez, só para canais que alguém está assistindo, e guardados por 3 dias. O que não fica pronto 3 minutos antes da cena fica para a próxima vez. No editor aparece a imagem no lugar do trecho.

## Narrador

Uma voz clonada anuncia os programas nas cenas de tela cheia. A voz é criada em **Live TV → Biblioteca → Narrador**, com uma gravação curta e o texto dela.

Na aba Design, a narração é um elemento da cena, como um texto. Em **Dados ao vivo**, escolha a do programa atual, do próximo, do depois do próximo ou uma frase livre. Ela aparece na linha do tempo, onde você define o lugar e a duração, e cada cena pode ter até 8. Se a fala for maior que o bloco, ela acelera para caber, sem mudar o tom; se for menor, fica como está. Com a narração selecionada, o painel direito tem a frase, a voz, o modo de fala e o botão de testar. A frase usa as mesmas tags dos textos: `{now.title}`, `{next.title}`, `{later.title}` e `{channel.name}`.

Cada frase é gerada minutos antes de ir ao ar, só para canais que alguém está assistindo. Se não ficar pronta a tempo, a cena passa sem voz.

A geração roda em outro container, sem placa de vídeo, limitada por `cpus`:

```yaml
  ether-voz:
    image: ghcr.io/victorhupo/ether-stremio:voz
    container_name: ether-voz
    restart: unless-stopped
    cpus: 4
    cpu_shares: 128
    mem_limit: 12g
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    volumes:
      - ether_voz_modelo:/modelo
```

No serviço do Ether entra a variável `ETHER_NARRATOR_URL: http://ether-voz:8090`. Os dois precisam estar na mesma rede, e a porta 8090 não deve ser publicada: o serviço não tem senha. Na primeira vez ele baixa o modelo (4,5 GB) para o volume. O processador precisa ter AVX2.

O motor é o [qwen3-tts](https://github.com/gabriele-mastrapasqua/qwen3-tts) (MIT), com o modelo Qwen3-TTS 1.7B Base (Apache-2.0). Use só a sua voz ou a de quem autorizou.

## Atualizações

Duas vezes por dia, a automação confere se saiu uma versão estável do Ether, aplica a mudança, roda os testes e gera a imagem. Se a mudança não encaixar ou algum teste falhar, `latest` continua na última versão que funcionou. O histórico fica em [VERSOES.md](VERSOES.md).

## Licença

GPL-3.0, a mesma do Ether. O código completo de cada imagem é o da versão correspondente do Ether mais a pasta `patch` deste repositório.
