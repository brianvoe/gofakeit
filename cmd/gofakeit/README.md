# Gofakeit Command Line Tool

Run gofakeit via that command line.
All functions are available to run in lowercase and if they require additional parameters you may pass by space seperation.

### Installation

```go
go install -v github.com/brianvoe/gofakeit/v7/cmd/gofakeit@latest
```

### Example

```bash
gofakeit firstname // billy
gofakeit sentence 5 // Exercitationem occaecati sed dignissimos inventore.
gofakeit shufflestrings hello,world,whats,up // ["up","hello","whats","world"]
gofakeit album // {"name":"Fearless","genre":"Funk","label":"Domino"}

// You can also pass in a loop flag to output a specific function multiple times
gofakeit sentence -loop=5
```

Structs, maps and lists are printed as json.

### Params

Params are passed in order after the function, or by name with `-param=value`.
A bool param on its own, like `-indent`, is true.
Run `gofakeit list [category] [function]` to see the params of a function.

```bash
gofakeit number 1 10
gofakeit number -min=1 -max=10
```

### Fields

Json, csv, xml, sql and fixed_width take fields, a comma separated list of `name:function`.
A name on its own is also the function. `autoincrement` counts up from 1.

```bash
gofakeit json -fields=id:autoincrement,name:firstname,email -type=array -rowcount=3 -indent
gofakeit csv -fields=id:uuid,firstname,lastname -rowcount=10
gofakeit sql -table=people -count=5 -fields=id:autoincrement,name:firstname
```

When a field needs params, pass the fields as a json array.

```bash
gofakeit csv -fields='[{"name":"age","function":"number","params":{"min":"18","max":"65"}}]'
```

### List of available functions

```bash
gofakeit list

// You may also pass a category and/or function to get a specific function data
gofakeit list [category] [function]
```

![](https://raw.githubusercontent.com/brianvoe/gofakeit/master/cmd/gofakeit/cmd.gif)
