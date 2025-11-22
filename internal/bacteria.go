package sim

import (
	"encoding/binary"
	"hash/fnv"
	"math"
	"math/rand"
)

// =========================================================
// ====================== UTILITIES ========================
// =========================================================

// Converts a float64 to a stable 64-bit hash
func hashFloat(v float64) uint64 {
	h := fnv.New64a()
	b := make([]byte, 8)
	binary.LittleEndian.PutUint64(b, math.Float64bits(v))
	h.Write(b)
	return h.Sum64()
}

// ComputeGenomeHash generates a hash based on key evolutionary stats.
// Used to group bacteria into "species" (identical hash → same species).
func (b *Bacterium) ComputeGenomeHash() uint64 {
	h := fnv.New64a()

	vals := []float64{
		b.Speed, b.Vision, b.Size,
		b.Aggression, b.Stealth,
		b.Aggression, b.Stealth,
		b.Attack, b.Defense,
		b.MutationStrength,
	}

	for _, v := range vals {
		x := hashFloat(v)
		buf := make([]byte, 8)
		binary.LittleEndian.PutUint64(buf, x)
		h.Write(buf)
	}

	return h.Sum64()
}

// =========================================================
// ======================  VECTORS  ========================
// =========================================================

type Vec2 struct {
	X, Y float64
}

func (v Vec2) Sub(o Vec2) Vec2 {
	return Vec2{v.X - o.X, v.Y - o.Y}
}

func Normalize(v Vec2) Vec2 {
	length := math.Sqrt(v.X*v.X + v.Y*v.Y)
	if length == 0 {
		return Vec2{0, 0}
	}
	return Vec2{v.X / length, v.Y / length}
}

// =========================================================
// ================== MOVEMENT TARGETS ======================
// =========================================================

type MovementTargetType int

const (
	TargetNone MovementTargetType = iota
	TargetNutrient
	TargetWander
)

type MovementTarget struct {
	Type   MovementTargetType
	Pos    Vec2
	Object interface{} // pointer to nutrient, target, etc.
}

// =========================================================
// ===================  BACTERIUM DATA  =====================
// =========================================================

// Bacterium stores all stats, evolution data, and state.
type Bacterium struct {
	Pos        Vec2
	GenomeHash uint64 // hash used for species ID
	SpeciesID  uint64 // species = identical genome hash

	// ===== Core stats =====
	Speed     float64
	Vision    float64
	Size      float64
	Energy    float64
	MaxEnergy float64

	// ===== Behavioral traits =====
	Aggression float64
	Stealth    float64
	Attack     float64
	Defense    float64

	// ===== Evolution =====
	MutationStrength float64 // mutation amplitude

	// ===== Action rates =====
	DeathRate       float64
	ReplicationRate float64
	MutationRate    float64

	// ===== Runtime state =====
	Dead    bool
	isBasic bool
	Target  MovementTarget
}

// =========================================================
// ====================  MOVEMENT AI  =======================
// =========================================================

// RandomWanderTarget picks a random point around the bacterium.
func (b *Bacterium) RandomWanderTarget() MovementTarget {
	offset := Vec2{
		X: rand.Float64()*100 - 50,
		Y: rand.Float64()*100 - 50,
	}

	return MovementTarget{
		Type: TargetWander,
		Pos:  Vec2{b.Pos.X + offset.X, b.Pos.Y + offset.Y},
	}
}

// MoveTowards moves in a straight line toward the target.
func (b *Bacterium) MoveTowards(target Vec2) {
	dir := Normalize(target.Sub(b.Pos))
	b.Pos.X += dir.X * b.Speed
	b.Pos.Y += dir.Y * b.Speed
}

// =========================================================
// ==================  EVOLUTION / LIFE  ====================
// =========================================================

// TryDie removes the bacterium from simulation.
// - dies instantly at Energy <= 0
// - otherwise dies with probability DeathRate
func (b *Bacterium) TryDie() bool {
	if b.Energy <= 0 {
		b.Dead = true
		return true
	}
	if rand.Float64() < b.DeathRate {
		b.Dead = true
		return true
	}
	return false
}

// TryReplicate clones the bacterium (no mutation).
func (b *Bacterium) TryReplicate() *Bacterium {
	if b.Energy < 1 {
		return nil
	}

	if rand.Float64() < b.ReplicationRate {
		b.Energy -= 1

		child := *b
		child.Pos = Vec2{
			X: b.Pos.X + rand.Float64()*10 - 5,
			Y: b.Pos.Y + rand.Float64()*10 - 5,
		}
		return &child
	}

	return nil
}

// TryMutate creates an offspring with mutated stats.
// Mutation strength determines how big the changes are.
func (b *Bacterium) TryMutate() *Bacterium {
	if b.Energy < 1 {
		return nil
	}

	if rand.Float64() < b.MutationRate {
		b.Energy -= 1
		child := *b

		child.Pos = Vec2{
			X: b.Pos.X + rand.Float64()*10 - 5,
			Y: b.Pos.Y + rand.Float64()*10 - 5,
		}

		// Mutation helper
		mutate := func(v float64) float64 {
			return v + (rand.Float64()*2-1)*b.MutationStrength
		}

		// Mutate stats
		child.Speed = mutate(child.Speed)
		child.Vision = mutate(child.Vision)
		child.Size = mutate(child.Size)
		child.MaxEnergy = mutate(child.MaxEnergy)
		child.Aggression = mutate(child.Aggression)
		child.Stealth = mutate(child.Stealth)
		child.Attack = mutate(child.Attack)
		child.Defense = mutate(child.Defense)
		child.MutationStrength = mutate(child.MutationStrength)

		child.GenomeHash = child.ComputeGenomeHash()
		child.SpeciesID = child.GenomeHash
		child.isBasic = false

		return &child
	}

	return nil
}

// =========================================================
// =============  CONSTRUCTOR: BASIC BACTERIUM  =============
// =========================================================

// NewBasicBacterium creates a default, non-mutated ancestor organism.
func NewBasicBacterium(x, y float64) *Bacterium {
	b := &Bacterium{
		Pos: Vec2{X: x, Y: y},

		// Base stats
		Speed:     1,
		Vision:    1,
		Size:      1,
		Energy:    10,
		MaxEnergy: 10,

		// Behavior
		Aggression:       0,
		Stealth:          0,
		Attack:           0,
		Defense:          0,
		MutationStrength: 0.03,

		// Base evolutionary rates
		DeathRate:       0.01,
		ReplicationRate: 0.04,
		MutationRate:    0.04,

		Dead:    false,
		isBasic: true,
		Target:  MovementTarget{Type: TargetNone},
	}

	// Generate species identity
	b.GenomeHash = b.ComputeGenomeHash()
	b.SpeciesID = b.GenomeHash

	return b
}
