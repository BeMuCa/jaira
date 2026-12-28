// The board benchmark is a module of its own, so that go build, vet and test
// ./... of the jaira repository never see it. It has no package itself: the
// start project base2/ is a separate module, copied into every run.
module github.com/BeMuCa/jaira/bench

go 1.26
