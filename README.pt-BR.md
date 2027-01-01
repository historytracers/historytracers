[![Contributor Covenant](https://img.shields.io/badge/Contributor%20Covenant-2.1-4baaaa.svg)](CODE_OF_CONDUCT.md)
![CodeRabbit Pull Request Reviews](https://img.shields.io/coderabbit/prs/github/historytracers/historytracers?utm_source=oss&utm_medium=github&utm_campaign=historytracers%2Fhistorytracers&labelColor=171717&color=FF570A&link=https%3A%2F%2Fcoderabbit.ai&label=CodeRabbit+Reviews)

## O que é History Tracers?

Este projeto é um software livre distribuído sob a licença `GPL 3 ou posterior`. Todo o conteúdo do projeto está licenciado sob [CC BY-NC 4.0 DEED](https://creativecommons.org/licenses/by-nc/4.0/), a menos que seja indicado o contrário.

**History Tracers** é mais do que um site educacional — é um ecossistema de aprendizagem construído para todos. Seja você um estudante ansioso por compreender, um professor buscando novas formas de explicar, ou simplesmente uma mente curiosa, este projeto foi feito para você. Todo o conteúdo é gratuito, disponível em vários idiomas, e pensado para que **quando você entende *por que* algo funciona, nunca esquece *como* funciona.**

<p align="center">
  <img src="images/HistoryTracers/EditorViewer.jpg" alt="Visor e Editor do History Tracers" width="700" />
  <br />
  <em>O Visor e o Editor do History Tracers — ferramentas de software livre criadas para que todos possam aprender e ensinar.</em>
</p>

A imagem acima mostra os dois aplicativos de software no coração deste projeto: o **Visor** e o **Editor**. O Visor é a sua porta de entrada para o conhecimento — permite navegar pelas lições, ver imagens, ouvir narrações em áudio e explorar conteúdos interativos. O Editor é a sua porta de entrada para a contribuição — oferece uma interface simples para escrever novos textos, adicionar fontes e publicar conteúdos educativos em diversos idiomas. Juntos, eles formam um ecossistema de aprendizagem completo: **um lado ensina, o outro aprende, e ambos são gratuitos para todos.**

## Por que Outro Projeto Educacional?

Ensinar costuma ser um desafio diário tanto para estudantes quanto para professores, cada um por razões diferentes. Nosso objetivo é apoiar ambos os lados do processo de aprendizagem, oferecendo diversas ferramentas que tornem o conhecimento acessível, envolvente e pessoal.

### A Principal Ferramenta

Não é surpresa que a principal ferramenta de ensino em *History Tracers* seja **VOCÊ**. Através do nosso próprio corpo e experiências, exploramos diferentes ciências. Suas mãos, seus dedos, seus passos — tudo isso são instrumentos de aprendizagem.

### Textos com Áudio

Com exceção de duas seções que em breve receberão áudio (*História Geral* e *Acontecimentos Históricos*), todos os textos do projeto já contam com narração. Assim, além de ler e praticar, você também pode ouvir o conteúdo sempre que quiser — no ônibus, durante uma caminhada ou antes de dormir.

### Imagens

Textos puramente escritos podem ser desafiadores para algumas pessoas. Por isso, apresentamos conteúdos ilustrados sempre que necessário. Uma única imagem pode substituir mil palavras de explicação.

### Genealogia

As relações familiares desempenham um papel importante na educação, pois fazem com que o conhecimento se torne, literalmente, parte de nossas vidas. Quando você vê sua própria árvore genealógica conectada à história dos números, a matemática deixa de ser abstrata — ela se torna pessoal.

### Práticas

O ensino teórico é importante, mas ciência sem prática não é ciência. Por isso, a maioria dos textos inclui, ao final, perguntas com respostas para que você possa verificar sua compreensão. Além disso, alguns textos apresentam práticas que podem ser realizadas em casa. **Experimente agora — aprender fazendo é o tipo mais profundo de aprendizagem.**

### Multidisciplinaridade

A palavra que dá nome a esta seção é longa e igualmente profunda. Ela ressalta a importância de apresentar conteúdos de diferentes disciplinas em conjunto. Por isso, um mesmo texto do *History Tracers* pode aparecer em várias seções. **O conhecimento não vive em caixas isoladas — ele se conecta, como os galhos de uma árvore.**

### Vídeos

Em alguns textos, também apresentamos vídeos para ilustrar ainda mais o conteúdo, trazendo história e ciência à vida através da imagem e do som.

## Por que precisamos de mais um projeto de genealogia?

Existem diversos projetos de genealogia disponíveis para ajudar as pessoas a construir sua árvore genealógica. Alguns desses projetos são colaborativos, permitindo que as pessoas trabalhem em conjunto para descobrir seus ancestrais. Nosso projeto não tem a intenção de ser apenas mais um software ou site de árvores genealógicas para competir com os outros. O principal objetivo do projeto é auxiliar as pessoas a utilizar o método científico e compreender como o conhecimento sobre as famílias se desenvolve ao longo do tempo. Além disso, destacamos a participação das famílias em momentos históricos significativos.

Além das relações familiares, o projeto aborda a lógica através do ensino de diversas ciências em conjunto, visando compreender não apenas nós mesmos e nossas famílias, mas também o universo como um todo.

## Por que não consigo acessar o conteúdo no meu computador?

Este projeto possui uma estrutura para evitar recarregamentos de página e não possui um único arquivo contendo todo o seu código-fonte. Ao tentar abrir o arquivo `index.html` localmente, é necessário carregar outros arquivos `javascript`, o que faz com que o navegador interprete a solicitação como uma requisição [CORS](https://developer.mozilla.org/en-US/docs/Web/HTTP/CORS/Errors/CORSRequestNotHttp?utm_source=devtools&utm_medium=firefox-cors-errors&utm_campaign=default), bloqueando o acesso.

Para permitir o acesso ao conteúdo do projeto localmente, desenvolvemos um servidor web utilizando [GO](https://go.dev/). Após instalar o GO em seu computador, você poderá acessar o conteúdo executando o seguinte comando:

```sh
$ go run src/history_tracers.go
Listening Port 12345 without devmode content /
```

E depois disso, abra um navegador e acesse `http://localhost:12345`.

## Como adicionar um novo idioma?

Para incluir um novo idioma no projeto, primeiro é necessário criar um diretório. Em seguida, execute o script que gera todos os arquivos para você::

```sh
$ mkdir lang/es-ES
$ cd scripts
$ bash create_language.sh --path "es-ES" --msg "Aguardando traducción"
```

Por fim, você poderá adicionar conteúdo em outro idioma. Recomenda-se começar trabalhando com os arquivos cujos nomes não seguem o formato [Universal Unique Identifier](https://developer.mozilla.org/en-US/docs/Glossary/UUID).

## Fontes

O diretório `lang/sources/` contém arquivos JSON com as fontes referenciadas em cada arquivo de conteúdo. Cada arquivo de conteúdo faz referência a um arquivo de fontes correspondente no diretório `lang/sources/`, onde as citações de fontes são categorizadas em:

- **primary_sources**: Fontes históricas ou acadêmicas primárias
- **reference_sources**: Materiais de referência e fontes secundárias
- **religious_sources**: Textos e documentos religiosos
- **social_media_sources**: Referências de redes sociais

## Como compilar o *History Tracers*

O *History Tracers* utiliza o **GNU Make** como sistema de compilação.

### Configuração inicial (primeira vez)

Se for um clone fresco, primeiro inicialize o submódulo do projeto:

```sh
git submodule update --init
```

Em seguida, gere os arquivos do sistema de compilação:

```sh
./bootstrap
```

Isso executa `autoreconf` para gerar o script configure e outros arquivos necessários.

### Configuração

Após executar o bootstrap (ou se você tiver um script configure existente), execute `./configure` para configurar o ambiente de compilação. Este script permite personalizar os caminhos de instalação e as opções do compilador:

```sh
$ ./configure [OPÇÕES]
```

Opções disponíveis:

- `--prefix=PREFIXO` - Diretório de prefixo de instalação [/usr]
- `--with-go-compiler=COMPILADOR` - Especificar o compilador Go (go, gccgo ou caminho completo) [auto]
- `--with-conf-path=CAMINHO` - Caminho do arquivo de configuração [/etc/historytracers/historytracers.conf]
- `--with-src-path=CAMINHO` - Caminho do diretório de origem [/var/www/htdocs/historytracers/]
- `--with-content-path=CAMINHO` - Caminho do diretório de conteúdo [/usr/share/historytracers/www/]
- `--with-log-path=CAMINHO` - Caminho do diretório de logs [/var/log/historytracers/]
- `--help` - Mostrar todas as opções disponíveis

Para ver uma lista completa de opções, execute:
```sh
$ ./configure --help
```

### Comandos de Compilação

```sh
$ make                    # Compilar publisher, editor e viewer
$ make all                # Alias para make
$ make publisher          # Compilar apenas o publisher
$ make editor             # Compilar apenas o editor
$ make dev                # Compilação de desenvolvimento (sem flags de otimização)
$ make prod               # Compilação de produção (com otimização)
```

### Compilação no Windows

O projeto pode ser compilado no Windows usando tanto o GNU Autotools (como no Linux) quanto diretamente com Go.

#### Opção 1: Usando Go diretamente

```powershell
cd src\publisher
go build -o historytracers-publisher.exe .

cd ..\editor
```

**Nota:** O editor requer que CGO esteja habilitado (o framework GUI Fyne precisa do OpenGL).

No Windows, execute:
```powershell
$env:CGO_ENABLED = "1"
go build -o historytracers-editor.exe .
```

Ou habilite CGO permanentemente:
```powershell
[System.Environment]::SetEnvironmentVariable("CGO_ENABLED", "1", "User")
go build -o historytracers-editor.exe .
```

Certifique-se de que gcc está no PATH (instale com MSYS2: `pacman -S mingw-w64-x86_64-toolchain`)

#### Opção 2: Usando Autotools (requer MSYS2 ou similar)

```sh
./configure
make
```

No Windows, o script configure define automaticamente os caminhos padrão:
- Configuração: `C:\ProgramData\historytracers\historytracers.conf`
- Conteúdo: `C:\inetpub\wwwroot\historytracers\`
- Logs: `C:\ProgramData\historytracers\log\`

### Processamento em Lote

A ferramenta de linha de comando do publisher processa tarefas de geração de conteúdo (minify, audio, GEDCOM, etc.). Execute com `--help` para ver as opções disponíveis.

### Publicar o Site

O diretório `www/` é o site que vai para o servidor. Crie ou atualize-o com:

```sh
$ build/historytracers-publisher -minify
```

**Envie sempre o diretório `www/` completo.** O Git o ignora (veja `.gitignore`), por isso `git diff` e `git status` nunca mostram os arquivos ou diretórios novos que estão nele. Lembre-se também dos arquivos ocultos, como `.htaccess` e `.well-known/`.

Dois de seus diretórios têm nomes parecidos, mas usos diferentes:

- **`www/bodies/`**: modelos das páginas, copiados de `bodies/`. O JavaScript os carrega no navegador do leitor e os preenche com o conteúdo de `lang/`.
- **`www/pages/`**: uma página HTML completa para cada endereço público, com seu próprio título, descrição e texto. Somente o publisher a cria (`src/publisher/pages.go`), por isso não existe um diretório `pages/` no código-fonte. As regras do `.htaccess` enviam esses arquivos quando alguém abre um endereço como `/?page=families`.

Sem `www/pages/`, os leitores continuam vendo o site, mas todos os endereços retornam primeiro o mesmo HTML, e os buscadores podem informar que as páginas estão duplicadas. Para verificar depois do envio, execute o comando abaixo. Ele deve mostrar o título da página, e não apenas `History Tracers`:

```sh
$ curl -s "https://www.historytracers.org/?page=families" | grep -o "<title>[^<]*"
```

### Testes

```sh
make test                 # Executar todos os testes em src/publisher, src/viewer e os testes unitários de JavaScript; os testes de src/editor são executados apenas quando BUILD_EDITOR está habilitado
```

O alvo `test` também executa os testes unitários de JavaScript (`src/js/test_ht_math.js`) com o executor de testes integrado do Node.js (`node --test`). É necessário Node.js >= 20; instale-o antes de executar `make test` (por exemplo, `dnf install nodejs` no Fedora, `apt install nodejs` no Debian/Ubuntu, ou consulte `packaging/historytracers-install-requirements.sh`).

Para executar um teste específico:

```sh
$ cd src/publisher && go test -run TestFunctionName ./...
$ cd src/editor && go test -run TestFunctionName ./...
```

### Qualidade de Código

```sh
$ make fmt                # Formatar todo o código Go (go fmt)
```

Formatação manual:

```sh
$ cd src/publisher && go fmt ./...
$ cd src/editor && go fmt ./...
```

### Gestão de Dependências

```sh
$ make deps               # Instalar dependências
$ make update-deps        # Atualizar todas as dependências
```

### Instalação e Limpeza

```sh
$ make install            # Instalar binários no sistema
$ make clean              # Remover artefatos de compilação
```

> **Status do Editor:** O History Tracers Editor está atualmente em desenvolvimento e **não está incluído** nos pacotes gerados por padrão. Para compilar e usar o editor, execute `./historytracers-installer.sh`.

