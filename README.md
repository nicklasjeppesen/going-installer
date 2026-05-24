# going-installer
Installer for the going project


#Run: 

```bash
go install 

going-installer
```
#trouble shooting cannot find command on - Mac
run: nano ~/.zshrc

Scroll to the bottom and add:
export PATH=$PATH:$(go env GOPATH)/bin

Save and close: Ctrl+O, Enter, Ctrl+X).


# Optional  
Instead of going-installer, run theses commands. 

## Go to the root of the project (only for mac and linux)
```bash
go build -o going main.go

mv going $(go env GOPATH)/bin/
```
