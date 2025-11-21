package main

import (
	"fmt"
	"plugin"
)

type GreeterFunc func(string) string

var GreeterFuncStub GreeterFunc = func(name string) string {
	return "not loaded"
}

func IntStub(v int) *int {
	return &v
}

func StrStub(v string) *string {
	return &v
}

type GreeterLib struct {
	VersionMajor int
	VersionMinor int
	VersionPatch int
	SomeString   string
	Greeter      GreeterFunc
	Greeter2     GreeterFunc
	plug         *plugin.Plugin
}

func (g *GreeterLib) SetPlug(plug *plugin.Plugin) {
	g.plug = plug
}

func LibLoadSym[T any](plug *plugin.Plugin, fname string, stub T) T {
	sym, err := plug.Lookup(fname)
	if err != nil {
		return stub
	}

	f, ok := sym.(T)
	if !ok {
		return stub
	}

	return f
}

func (g *GreeterLib) Load(path string) {
	plug, err := plugin.Open(path)
	if err != nil {
		panic(err)
	}

	g.SetPlug(plug)
	g.VersionMajor = *LibLoadSym(g.plug, "VERSION_MAJOR", IntStub(-1))
	g.VersionMinor = *LibLoadSym(g.plug, "VERSION_MINOR", IntStub(-1))
	g.VersionPatch = *LibLoadSym(g.plug, "VERSION_PATCH", IntStub(-1))
	g.SomeString = *LibLoadSym(g.plug, "SOME_STRING", StrStub("not set"))
	g.Greeter = LibLoadSym[func(string) string](g.plug, "Greeter", GreeterFuncStub)
	g.Greeter2 = LibLoadSym[func(string) string](g.plug, "Greeter2", GreeterFuncStub)
}

func main() {
	var g GreeterLib
	g.Load("./libgreeter.so")

	fmt.Printf("Loaded LibGreeter: v%v.%v.%v\n", g.VersionMajor, g.VersionMinor, g.VersionPatch)
	fmt.Println(g.Greeter("You"))
	fmt.Println(g.SomeString)
}
