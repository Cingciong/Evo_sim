package main

import (
	"math/rand"
	"time"

	"Evo_sim/internal"
)

func main() {
	rand.Seed(time.Now().UnixNano())

	env := sim.NewEnvironment(100, 100) // width=500, height=800

	basicSpawnRate := 0.01
	amountOfSteps := 10000

	for step := 0; step < amountOfSteps; step++ {
		env.UpdateEnergy() // decrease energy
		env.UpdateDeath()  // remove dead bacteria
		// ---- Spawn basic bacteria randomly ----
		if rand.Float64() < basicSpawnRate {
			if x, y, ok := env.FindRandomFreeTile(100); ok {
				b := sim.NewBasicBacterium(float64(x), float64(y)) // create at that position
				env.PlaceBacterium(b, x, y)
			}
		}
		// ---- Spawn nutrients ----
		env.SpawnNutrients(3000)

		bacteria := env.GetAllBacteria()

		// Shuffle bacteria for random update order
		for i := range bacteria {
			j := rand.Intn(i + 1)
			bacteria[i], bacteria[j] = bacteria[j], bacteria[i]
		}
		// Update each bacterium
		for _, b := range bacteria {
			// Example actions:
			b.Energy -= 1
			if b.TryDie() {
				env.RemoveBacterium(b)
			}
			// You can add movement, eating, replication, etc.
		}
	}
}
