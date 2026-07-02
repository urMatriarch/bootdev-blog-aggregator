module github.com/urMatriarch/blog-aggregator

go 1.26.3

replace github.com/urMatriarch/blog-aggregator/internal/config v0.0.0 => ./internal/config
replace github.com/urMatriarch/blog-aggregator/internal/handler v0.0.0 => ./internal/handler

require github.com/urMatriarch/blog-aggregator/internal/config v0.0.0
require github.com/urMatriarch/blog-aggregator/internal/handler v0.0.0