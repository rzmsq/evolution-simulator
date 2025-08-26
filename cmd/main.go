package main

import (
	"math/rand"
	"sync"
	"time"

	"evolution/consts"
	"evolution/environment"
	mic "evolution/microbe"
)

func main() {
	startSimulation(initMicrobesAndEnv())
}

func initMicrobesAndEnv() *environment.Environment {
	microbes := make([]mic.Microbe, 0, consts.COUNTLIFES)
	// Initialize microbes
	for i := 0; i < consts.COUNTLIFES; i++ {
		microbes = append(microbes, mic.Microbe{ID: i, X: rand.Intn(consts.MAXWIDTH), Y: rand.Intn(consts.MAXHEIGHT),
			Energy: rand.Intn(consts.MAXENERGY)})
	}

	env := &environment.Environment{}
	env.Init(microbes)
	return env
}

func startSimulation(env *environment.Environment) {
	wg := &sync.WaitGroup{}
	mu := &sync.Mutex{}

	wg.Add(consts.COUNTLIFES)
	for i := 0; i < consts.COUNTLIFES; i++ {
		go life(env, i, wg, mu)
	}

	for {
		mu.Lock()
		env.UpdateCells()
		env.Print()
		mu.Unlock()
		time.Sleep(1 * time.Second)
	}

	wg.Wait()
}

func life(env *environment.Environment, idLife int, wg *sync.WaitGroup, mu *sync.Mutex) {
	defer wg.Done()

	for {
		mu.Lock()
		env.Microbes[idLife].Move()
		mu.Unlock()
		time.Sleep(1 * time.Second)
	}

}
