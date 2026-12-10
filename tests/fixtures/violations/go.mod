module example.com/violations

go 1.25

require github.com/stretchr/testify v1.12.1

replace github.com/stretchr/testify => ./testify // want: gomoddirectives
