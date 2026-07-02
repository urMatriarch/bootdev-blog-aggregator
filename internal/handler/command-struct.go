package handler

import (
	"github.com/urMatriarch/blog-aggregator/internal/config"
)

type State struct{
	Config		*config.Config
}

type Command struct{
	Name		string
	Arguments	[]string
}