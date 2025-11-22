package sim

import "math/rand"

// Tile can hold a bacterium and/or a nutrient
type Tile struct {
	Bact     *Bacterium
	Nutrient bool
}

// Environment represents a 2D grid of tiles
type Environment struct {
	Width, Height int
	Grid          [][]Tile
}

// NewEnvironment creates a new environment with given width and height
func NewEnvironment(width, height int) *Environment {
	grid := make([][]Tile, width)
	for x := range grid {
		grid[x] = make([]Tile, height)
	}
	return &Environment{
		Width:  width,
		Height: height,
		Grid:   grid,
	}
}

// TileFree returns true if there is no bacterium on the tile
func (e *Environment) TileFree(x, y int) bool {
	if x < 0 || y < 0 || x >= e.Width || y >= e.Height {
		return false
	}
	return e.Grid[x][y].Bact == nil
}

// PlaceBacterium places a bacterium at the given coordinates
func (e *Environment) PlaceBacterium(b *Bacterium, x, y int) bool {
	if !e.TileFree(x, y) {
		return false
	}
	e.Grid[x][y].Bact = b
	b.Pos.X = float64(x)
	b.Pos.Y = float64(y)
	return true
}

// RemoveBacterium removes a bacterium from its current tile
func (e *Environment) RemoveBacterium(b *Bacterium) {
	x := int(b.Pos.X)
	y := int(b.Pos.Y)
	if x >= 0 && y >= 0 && x < e.Width && y < e.Height && e.Grid[x][y].Bact == b {
		e.Grid[x][y].Bact = nil
	}
}

// SpawnNutrients randomly places the given amount of nutrients on empty tiles
func (e *Environment) SpawnNutrients(amount int) {
	for i := 0; i < amount; i++ {
		for attempts := 0; attempts < 100; attempts++ {
			x := rand.Intn(e.Width)
			y := rand.Intn(e.Height)
			tile := &e.Grid[x][y]
			if tile.Bact == nil && !tile.Nutrient {
				tile.Nutrient = true
				break
			}
		}
	}
}

// FindRandomFreeTile returns coordinates of a random empty tile or false if none found
func (e *Environment) FindRandomFreeTile(maxAttempts int) (int, int, bool) {
	for i := 0; i < maxAttempts; i++ {
		x := rand.Intn(e.Width)
		y := rand.Intn(e.Height)
		if e.TileFree(x, y) {
			return x, y, true
		}
	}
	return 0, 0, false
}

func (e *Environment) GetAllBacteria() []*Bacterium {
	var bacteria []*Bacterium
	for x := 0; x < e.Width; x++ {
		for y := 0; y < e.Height; y++ {
			if e.Grid[x][y].Bact != nil {
				bacteria = append(bacteria, e.Grid[x][y].Bact)
			}
		}
	}
	return bacteria
}

// UpdateEnergy decreases energy of all bacteria by 1
func (e *Environment) UpdateEnergy() {
	bacteria := e.GetAllBacteria()
	for _, b := range bacteria {
		b.Energy -= 1
	}
}

// UpdateDeath removes bacteria that die (energy <= 0 or by death probability)
func (e *Environment) UpdateDeath() {
	bacteria := e.GetAllBacteria()
	for _, b := range bacteria {
		if b.TryDie() {
			e.RemoveBacterium(b)
		}
	}
}
