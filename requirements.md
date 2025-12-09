# Comandos necessários para iniciar um projeto Cobra CLI

```sh
# Crie o diretório do projeto e acesse-o
mkdir projectname
cd projectname

# Instale o cobra-cli
go install github.com/spf13/cobra-cli@latest

# Inicialize o módulo Go
go mod init modulename

# Inicialize o projeto Cobra CLI
cobra-cli init .

# Atualize a dependência cobra
go get -u github.com/spf13/cobra/cobra@v1.3.0

# Adicione um novo comando
cobra-cli add comandname
```
