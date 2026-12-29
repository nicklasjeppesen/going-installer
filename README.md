# going-installer
Installer for the going project


#Run: 

```bash
go install 

going-installer
```

# New project
```bash
going-installer new myproject
```

The project gets its own empty git repository on the branch `main`. The first commit is yours to make.

# Update
Update going-installer to the latest version:

```bash
going-installer update
```

See which version you have with `going-installer --version`.

If your version does not have the `update` command yet, run this once:

```bash
go install github.com/nicklasjeppesen/going-installer@latest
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
go install

ln -sf going-installer $(go env GOPATH)/bin/going
```

`going` is a link to going-installer, so `going update` updates both.
