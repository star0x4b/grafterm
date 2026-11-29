/*
Package mocks will have all the mocks of the library.
*/
package mocks // import "github.com/slok/grafterm/internal/mocks"

// Controller mocks.
//go:generate go run github.com/vektra/mockery/v2@v2.53.8 --output ./controller --outpkg controller --dir ../controller --name Controller

// Render mocks.
//go:generate go run github.com/vektra/mockery/v2@v2.53.8 --output ./view/render --outpkg render --dir ../view/render --name Renderer
//go:generate go run github.com/vektra/mockery/v2@v2.53.8 --output ./view/render --outpkg render --dir ../view/render --name GaugeWidget
//go:generate go run github.com/vektra/mockery/v2@v2.53.8 --output ./view/render --outpkg render --dir ../view/render --name SinglestatWidget
//go:generate go run github.com/vektra/mockery/v2@v2.53.8 --output ./view/render --outpkg render --dir ../view/render --name GraphWidget

// Services mocks.
//go:generate go run github.com/vektra/mockery/v2@v2.53.8 --output ./service/metric --outpkg metric --dir ../service/metric --name Gatherer

// 3rd party
//go:generate go run github.com/vektra/mockery/v2@v2.53.8 --output ./github.com/prometheus/client_golang/api/prometheus/v1 --outpkg v1 --dir ./thirdparty/github.com/prometheus/client_golang/api/prometheus/v1 --name API
