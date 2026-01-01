package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/veandco/go-sdl2/sdl"
	"github.com/veandco/go-sdl2/ttf"
	"github.com/veandco/go-sdl2/mix"
)

// ==================== Constants ====================
const (
	SCREEN_WIDTH  = 1024
	SCREEN_HEIGHT = 768
	TARGET_FPS    = 60
	FRAME_DELAY   = 1000 / TARGET_FPS
)

// ==================== Enums ====================
type GameState int
const (
	MAIN_MENU GameState = iota
	PLAYING
	PAUSED
	GAME_OVER
	SHOP
	LEVEL_COMPLETE
)

type EntityType int
const (
	PLAYER EntityType = iota
	ENEMY_BASIC
	ENEMY_SHOOTER
	ENEMY_TANK
	BULLET_PLAYER
	BULLET_ENEMY
	POWERUP
	PARTICLE
	BOSS
)

type WeaponType int
const (
	BASIC WeaponType = iota
	SPREAD
	LASER
)

type UpgradeType int
const (
	HEALTH UpgradeType = iota
	FIRE_RATE
	DAMAGE
	SPEED
	SPECIAL
)

// ==================== Structs ====================
type Transform struct {
	X, Y     float64
	Dx, Dy   float64
	Rotation float64
	Scale    float64
}

func NewTransform(x, y float64) *Transform {
	return &Transform{
		X: x, Y: y,
		Dx: 0, Dy: 0,
		Rotation: 0,
		Scale:    1.0,
	}
}

func (t *Transform) Update(deltaTime float64) {
	t.X += t.Dx * deltaTime
	t.Y += t.Dy * deltaTime
}

func (t *Transform) GetRect(w, h float64) sdl.FRect {
	return sdl.FRect{
		X: float32(t.X - w/2),
		Y: float32(t.Y - h/2),
		W: float32(w),
		H: float32(h),
	}
}

func (t *Transform) DistanceTo(other *Transform) float64 {
	dx := other.X - t.X
	dy := other.Y - t.Y
	return math.Sqrt(dx*dx + dy*dy)
}

type Health struct {
	Current        int
	Max            int
	IsInvincible   bool
	InvincibleTimer float64
}

func NewHealth(maxHealth int) *Health {
	return &Health{
		Current:        maxHealth,
		Max:            maxHealth,
		IsInvincible:   false,
		InvincibleTimer: 0,
	}
}

func (h *Health) IsAlive() bool {
	return h.Current > 0
}

func (h *Health) TakeDamage(damage int) {
	if !h.IsInvincible {
		h.Current -= damage
		if h.Current < 0 {
			h.Current = 0
		}
		h.IsInvincible = true
		h.InvincibleTimer = 0.5 // 0.5 seconds invincibility
	}
}

func (h *Health) Heal(amount int) {
	h.Current += amount
	if h.Current > h.Max {
		h.Current = h.Max
	}
}

func (h *Health) Update(deltaTime float64) {
	if h.IsInvincible {
		h.InvincibleTimer -= deltaTime
		if h.InvincibleTimer <= 0 {
			h.IsInvincible = false
		}
	}
}

type Weapon struct {
	Type        WeaponType
	FireRate    float64 // Shots per second
	FireTimer   float64
	Damage      int
	BulletSpeed float64
	SpreadCount int
	SpreadAngle float64
}

func NewWeapon(wtype WeaponType) *Weapon {
	w := &Weapon{
		Type:        wtype,
		FireTimer:   0,
	}

	switch wtype {
	case BASIC:
		w.FireRate = 5.0
		w.Damage = 10
		w.BulletSpeed = 600.0
		w.SpreadCount = 1
	case SPREAD:
		w.FireRate = 3.0
		w.Damage = 8
		w.BulletSpeed = 500.0
		w.SpreadCount = 5
		w.SpreadAngle = 30.0
	case LASER:
		w.FireRate = 10.0
		w.Damage = 15
		w.BulletSpeed = 800.0
		w.SpreadCount = 1
	}

	return w
}

func (w *Weapon) CanFire() bool {
	return w.FireTimer <= 0
}

func (w *Weapon) Update(deltaTime float64) {
	if w.FireTimer > 0 {
		w.FireTimer -= deltaTime
	}
}

func (w *Weapon) Fire() {
	w.FireTimer = 1.0 / w.FireRate
}

type Renderable struct {
	Color    color.RGBA
	Width    int
	Height   int
	IsCircle bool
}

func NewRenderable(c color.RGBA, w, h int, circle bool) *Renderable {
	return &Renderable{
		Color:    c,
		Width:    w,
		Height:   h,
		IsCircle: circle,
	}
}

// ==================== Entity Interface ====================
type Entity interface {
	Update(deltaTime float64)
	Render(renderer *sdl.Renderer)
	CollidesWith(other Entity) bool
	IsActive() bool
	SetActive(bool)
	GetTransform() *Transform
	GetType() EntityType
}

// ==================== Base Entity ====================
type BaseEntity struct {
	Type      EntityType
	Transform *Transform
	Active    bool
	Lifetime  float64
}

func NewBaseEntity(t EntityType, x, y float64) *BaseEntity {
	return &BaseEntity{
		Type:      t,
		Transform: NewTransform(x, y),
		Active:    true,
		Lifetime:  -1,
	}
}

func (e *BaseEntity) Update(deltaTime float64) {
	e.Transform.Update(deltaTime)
	if e.Lifetime > 0 {
		e.Lifetime -= deltaTime
		if e.Lifetime <= 0 {
			e.Active = false
		}
	}
}

func (e *BaseEntity) IsActive() bool {
	return e.Active
}

func (e *BaseEntity) SetActive(active bool) {
	e.Active = active
}

func (e *BaseEntity) GetTransform() *Transform {
	return e.Transform
}

func (e *BaseEntity) GetType() EntityType {
	return e.Type
}

func (e *BaseEntity) CollidesWith(other Entity) bool {
	rect1 := e.Transform.GetRect(20, 20)
	rect2 := other.GetTransform().GetRect(20, 20)
	return rect1.HasIntersection(&rect2)
}

// ==================== Bullet ====================
type Bullet struct {
	*BaseEntity
	Damage     int
	Renderable *Renderable
}

func NewBullet(x, y, angle, speed float64, dmg int, bulletType EntityType) *Bullet {
	b := &Bullet{
		BaseEntity: NewBaseEntity(bulletType, x, y),
		Damage:     dmg,
	}

	rad := angle * math.Pi / 180.0
	b.Transform.Dx = math.Cos(rad) * speed
	b.Transform.Dy = math.Sin(rad) * speed

	if bulletType == BULLET_PLAYER {
		b.Renderable = NewRenderable(color.RGBA{0, 255, 255, 255}, 8, 8, true)
	} else {
		b.Renderable = NewRenderable(color.RGBA{255, 50, 50, 255}, 6, 6, true)
	}

	b.Lifetime = 3.0
	return b
}

func (b *Bullet) Update(deltaTime float64) {
	b.BaseEntity.Update(deltaTime)

	// Screen bounds check
	if b.Transform.X < 0 || b.Transform.X > SCREEN_WIDTH ||
		b.Transform.Y < 0 || b.Transform.Y > SCREEN_HEIGHT {
		b.Active = false
	}
}

func (b *Bullet) Render(renderer *sdl.Renderer) {
	renderer.SetDrawColor(b.Renderable.Color.R, b.Renderable.Color.G,
		b.Renderable.Color.B, b.Renderable.Color.A)

	rect := b.Transform.GetRect(float64(b.Renderable.Width), float64(b.Renderable.Height))

	if b.Renderable.IsCircle {
		// Draw circle bullet
		for w := 0; w < b.Renderable.Width; w++ {
			for h := 0; h < b.Renderable.Height; h++ {
				dx := float64(w) - float64(b.Renderable.Width)/2.0
				dy := float64(h) - float64(b.Renderable.Height)/2.0
				if dx*dx+dy*dy <= math.Pow(float64(b.Renderable.Width)/2.0, 2) {
					renderer.DrawPoint(int32(rect.X)+int32(w), int32(rect.Y)+int32(h))
				}
			}
		}
	} else {
		renderer.FillRectF(&rect)
	}
}

// ==================== Laser ====================
type Laser struct {
	*BaseEntity
	Damage      int
	Length      float64
	MaxLength   float64
	GrowthRate  float64
}

func NewLaser(x, y, angle, speed float64, dmg int) *Laser {
	l := &Laser{
		BaseEntity: NewBaseEntity(BULLET_PLAYER, x, y),
		Damage:     dmg,
		Length:     0,
		MaxLength:  300,
		GrowthRate: 2000,
	}

	rad := angle * math.Pi / 180.0
	l.Transform.Dx = math.Cos(rad) * speed
	l.Transform.Dy = math.Sin(rad) * speed
	l.Lifetime = 0.2
	return l
}

func (l *Laser) Update(deltaTime float64) {
	l.BaseEntity.Update(deltaTime)
	l.Length += l.GrowthRate * deltaTime
	if l.Length > l.MaxLength {
		l.Length = l.MaxLength
	}

	if l.Transform.X < 0 || l.Transform.X > SCREEN_WIDTH ||
		l.Transform.Y < 0 || l.Transform.Y > SCREEN_HEIGHT {
		l.Active = false
	}
}

func (l *Laser) Render(renderer *sdl.Renderer) {
	rad := math.Atan2(l.Transform.Dy, l.Transform.Dx)
	endX := l.Transform.X + math.Cos(rad)*l.Length
	endY := l.Transform.Y + math.Sin(rad)*l.Length

	// Draw laser core
	renderer.SetDrawColor(0, 255, 255, 255)
	renderer.DrawLine(
		int32(l.Transform.X),
		int32(l.Transform.Y),
		int32(endX),
		int32(endY),
	)

	// Draw laser glow
	renderer.SetDrawColor(255, 255, 255, 100)
	for i := 0; i < 3; i++ {
		renderer.DrawLine(
			int32(l.Transform.X),
			int32(l.Transform.Y)+int32(i)-1,
			int32(endX),
			int32(endY)+int32(i)-1,
		)
	}
}

// ==================== Player ====================
type Player struct {
	*BaseEntity
	Health              *Health
	Weapon              *Weapon
	Renderable          *Renderable
	Score               int
	Coins               int
	Upgrades            []UpgradeType
	SpecialAbilityTimer float64
	BlinkTimer          float64
}

func NewPlayer(x, y float64) *Player {
	p := &Player{
		BaseEntity: NewBaseEntity(PLAYER, x, y),
		Health:     NewHealth(100),
		Weapon:     NewWeapon(BASIC),
		Renderable: NewRenderable(color.RGBA{0, 150, 255, 255}, 30, 30, true),
		Score:      0,
		Coins:      0,
		Upgrades:   make([]UpgradeType, 0),
	}
	return p
}

func (p *Player) Update(deltaTime float64) {
	p.BaseEntity.Update(deltaTime)
	p.Health.Update(deltaTime)
	p.Weapon.Update(deltaTime)
	
	if p.SpecialAbilityTimer > 0 {
		p.SpecialAbilityTimer -= deltaTime
	}
	p.BlinkTimer += deltaTime

	// Screen bounds check
	if p.Transform.X < 0 {
		p.Transform.X = 0
	}
	if p.Transform.X > SCREEN_WIDTH {
		p.Transform.X = SCREEN_WIDTH
	}
	if p.Transform.Y < 0 {
		p.Transform.Y = 0
	}
	if p.Transform.Y > SCREEN_HEIGHT {
		p.Transform.Y = SCREEN_HEIGHT
	}
}

func (p *Player) Render(renderer *sdl.Renderer) {
	renderer.SetDrawColor(p.Renderable.Color.R, p.Renderable.Color.G,
		p.Renderable.Color.B, p.Renderable.Color.A)

	rect := p.Transform.GetRect(float64(p.Renderable.Width), float64(p.Renderable.Height))

	if p.Renderable.IsCircle {
		// Draw circular player
		for w := 0; w < p.Renderable.Width; w++ {
			for h := 0; h < p.Renderable.Height; h++ {
				dx := float64(w) - float64(p.Renderable.Width)/2.0
				dy := float64(h) - float64(p.Renderable.Height)/2.0
				if dx*dx+dy*dy <= math.Pow(float64(p.Renderable.Width)/2.0, 2) {
					renderer.DrawPoint(int32(rect.X)+int32(w), int32(rect.Y)+int32(h))
				}
			}
		}

		// Draw direction indicator
		angle := p.Transform.Rotation * math.Pi / 180.0
		endX := p.Transform.X + math.Cos(angle)*25
		endY := p.Transform.Y + math.Sin(angle)*25
		renderer.DrawLine(
			int32(p.Transform.X),
			int32(p.Transform.Y),
			int32(endX),
			int32(endY),
		)
	} else {
		renderer.FillRectF(&rect)
	}

	// Draw invincibility blink effect
	if p.Health.IsInvincible {
		if math.Mod(p.BlinkTimer, 0.1) < 0.05 {
			renderer.SetDrawColor(255, 255, 255, 100)
			bigRect := p.Transform.GetRect(float64(p.Renderable.Width+5), float64(p.Renderable.Height+5))
			renderer.DrawRectF(&bigRect)
		}
	}
}

func (p *Player) Move(dx, dy float64) {
	p.Transform.Dx = dx * 300.0
	p.Transform.Dy = dy * 300.0
}

func (p *Player) RotateTo(targetX, targetY float64) {
	dx := targetX - p.Transform.X
	dy := targetY - p.Transform.Y
	p.Transform.Rotation = math.Atan2(dy, dx) * 180.0 / math.Pi
}

func (p *Player) Fire() []Entity {
	var bullets []Entity

	if p.Weapon.CanFire() {
		p.Weapon.Fire()

		switch p.Weapon.Type {
		case BASIC:
			bullet := NewBullet(
				p.Transform.X, p.Transform.Y,
				p.Transform.Rotation,
				p.Weapon.BulletSpeed,
				p.Weapon.Damage,
				BULLET_PLAYER,
			)
			bullets = append(bullets, bullet)

		case SPREAD:
			startAngle := p.Transform.Rotation - (p.Weapon.SpreadAngle*float64(p.Weapon.SpreadCount-1))/2.0
			for i := 0; i < p.Weapon.SpreadCount; i++ {
				angle := startAngle + p.Weapon.SpreadAngle*float64(i)
				bullet := NewBullet(
					p.Transform.X, p.Transform.Y,
					angle,
					p.Weapon.BulletSpeed,
					p.Weapon.Damage,
					BULLET_PLAYER,
				)
				bullets = append(bullets, bullet)
			}

		case LASER:
			laser := NewLaser(
				p.Transform.X, p.Transform.Y,
				p.Transform.Rotation,
				p.Weapon.BulletSpeed,
				p.Weapon.Damage,
			)
			bullets = append(bullets, laser)
		}
	}

	return bullets
}

func (p *Player) AddUpgrade(upgrade UpgradeType) {
	p.Upgrades = append(p.Upgrades, upgrade)
	switch upgrade {
	case HEALTH:
		p.Health.Max += 20
		p.Health.Heal(20)
	case FIRE_RATE:
		p.Weapon.FireRate *= 1.5
	case DAMAGE:
		p.Weapon.Damage += 5
	case SPEED:
		// Speed handled in move function
	}
}

// ==================== Enemy ====================
type Enemy struct {
	*BaseEntity
	Health              *Health
	Weapon              *Weapon
	Renderable          *Renderable
	Points              int
	ShootCooldown       float64
	AITimer             float64
	ChangeDirectionTimer float64
}

func NewEnemy(eType EntityType, x, y float64) *Enemy {
	e := &Enemy{
		BaseEntity: NewBaseEntity(eType, x, y),
		Weapon:     NewWeapon(BASIC),
		Points:     100,
	}

	// Set properties based on type
	switch eType {
	case ENEMY_BASIC:
		e.Health = NewHealth(30)
		e.Points = 100
		e.Renderable = NewRenderable(color.RGBA{255, 100, 100, 255}, 20, 20, true)
	case ENEMY_SHOOTER:
		e.Health = NewHealth(50)
		e.Weapon = NewWeapon(BASIC)
		e.Weapon.FireRate = 2.0
		e.Points = 200
		e.Renderable = NewRenderable(color.RGBA{255, 150, 50, 255}, 25, 25, true)
	case ENEMY_TANK:
		e.Health = NewHealth(200)
		e.Points = 500
		e.Renderable = NewRenderable(color.RGBA{150, 150, 255, 255}, 40, 40, true)
	}

	// Random initial movement direction
	e.Transform.Dx = rand.Float64()*200 - 100
	e.Transform.Dy = math.Abs(rand.Float64()*100) + 50

	return e
}

func (e *Enemy) Update(deltaTime float64) {
	e.BaseEntity.Update(deltaTime)
	e.Health.Update(deltaTime)
	e.Weapon.Update(deltaTime)

	if !e.Health.IsAlive() {
		e.Active = false
		return
	}

	if e.Transform.Y > SCREEN_HEIGHT+50 {
		e.Active = false
		return
	}

	// Simple AI behavior
	e.AITimer += deltaTime
	e.ChangeDirectionTimer += deltaTime

	if e.ChangeDirectionTimer > 1.0 {
		if rand.Float64() > 0.1 {
			e.Transform.Dx += (rand.Float64()*0.4 - 0.2) * 100
		}
		e.ChangeDirectionTimer = 0
	}

	// Screen bounds bounce
	if e.Transform.X < 0 || e.Transform.X > SCREEN_WIDTH {
		e.Transform.Dx = -e.Transform.Dx
	}

	// Shooting logic
	if e.Type == ENEMY_SHOOTER && e.Weapon.CanFire() {
		e.ShootCooldown -= deltaTime
		if e.ShootCooldown <= 0 {
			e.Weapon.Fire()
			e.ShootCooldown = 2.0
		}
	}
}

func (e *Enemy) Render(renderer *sdl.Renderer) {
	renderer.SetDrawColor(e.Renderable.Color.R, e.Renderable.Color.G,
		e.Renderable.Color.B, e.Renderable.Color.A)

	rect := e.Transform.GetRect(float64(e.Renderable.Width), float64(e.Renderable.Height))

	if e.Renderable.IsCircle {
		// Draw circular enemy
		for w := 0; w < e.Renderable.Width; w++ {
			for h := 0; h < e.Renderable.Height; h++ {
				dx := float64(w) - float64(e.Renderable.Width)/2.0
				dy := float64(h) - float64(e.Renderable.Height)/2.0
				if dx*dx+dy*dy <= math.Pow(float64(e.Renderable.Width)/2.0, 2) {
					renderer.DrawPoint(int32(rect.X)+int32(w), int32(rect.Y)+int32(h))
				}
			}
		}
	} else {
		renderer.FillRectF(&rect)
	}

	// Draw health bar
	if e.Health.Current < e.Health.Max {
		healthRatio := float64(e.Health.Current) / float64(e.Health.Max)
		healthBar := sdl.FRect{
			X: rect.X,
			Y: rect.Y - 10,
			W: rect.W * float32(healthRatio),
			H: 3,
		}
		renderer.SetDrawColor(0, 255, 0, 255)
		renderer.FillRectF(&healthBar)
	}
}

func (e *Enemy) FireAt(targetX, targetY float64) Entity {
	if e.Weapon.CanFire() {
		e.Weapon.Fire()

		dx := targetX - e.Transform.X
		dy := targetY - e.Transform.Y
		angle := math.Atan2(dy, dx) * 180.0 / math.Pi

		return NewBullet(
			e.Transform.X, e.Transform.Y,
			angle,
			e.Weapon.BulletSpeed*0.7,
			e.Weapon.Damage,
			BULLET_ENEMY,
		)
	}
	return nil
}

// ==================== PowerUp ====================
type PowerUp struct {
	*BaseEntity
	UpgradeType UpgradeType
	Renderable  *Renderable
	FloatTimer  float64
}

func NewPowerUp(x, y float64, upgradeType UpgradeType) *PowerUp {
	p := &PowerUp{
		BaseEntity: NewBaseEntity(POWERUP, x, y),
		UpgradeType: upgradeType,
		FloatTimer: 0,
	}

	switch upgradeType {
	case HEALTH:
		p.Renderable = NewRenderable(color.RGBA{0, 255, 0, 255}, 20, 20, true)
	case FIRE_RATE:
		p.Renderable = NewRenderable(color.RGBA{255, 255, 0, 255}, 20, 20, true)
	case DAMAGE:
		p.Renderable = NewRenderable(color.RGBA{255, 0, 0, 255}, 20, 20, true)
	case SPEED:
		p.Renderable = NewRenderable(color.RGBA{0, 255, 255, 255}, 20, 20, true)
	case SPECIAL:
		p.Renderable = NewRenderable(color.RGBA{255, 0, 255, 255}, 25, 25, true)
	}

	p.Lifetime = 10.0
	return p
}

func (p *PowerUp) Update(deltaTime float64) {
	p.BaseEntity.Update(deltaTime)
	p.FloatTimer += deltaTime

	// Floating effect
	p.Transform.Y += math.Sin(p.FloatTimer*2) * 0.5
}

func (p *PowerUp) Render(renderer *sdl.Renderer) {
	renderer.SetDrawColor(p.Renderable.Color.R, p.Renderable.Color.G,
		p.Renderable.Color.B, p.Renderable.Color.A)

	rect := p.Transform.GetRect(float64(p.Renderable.Width), float64(p.Renderable.Height))

	// Draw rotating square
	angle := p.FloatTimer * 2
	halfSize := float64(p.Renderable.Width) / 2.0

	// Calculate four corners
	var points [4]sdl.FPoint
	for i := 0; i < 4; i++ {
		a := angle + float64(i)*math.Pi/2.0
		points[i] = sdl.FPoint{
			X: float32(p.Transform.X + math.Cos(a)*halfSize),
			Y: float32(p.Transform.Y + math.Sin(a)*halfSize),
		}
	}

	// Draw rotating square
	for i := 0; i < 4; i++ {
		renderer.DrawLineF(
			points[i].X, points[i].Y,
			points[(i+1)%4].X, points[(i+1)%4].Y,
		)
	}

	// Draw blink effect
	if p.Lifetime < 3.0 && int(p.Lifetime*5)%2 == 0 {
		renderer.SetDrawColor(255, 255, 255, 150)
		glowRect := sdl.FRect{
			X: rect.X - 5,
			Y: rect.Y - 5,
			W: rect.W + 10,
			H: rect.H + 10,
		}
		renderer.DrawRectF(&glowRect)
	}
}

// ==================== Particle System ====================
type ParticleData struct {
	X, Y      float64
	Dx, Dy    float64
	Life      float64
	MaxLife   float64
	Color     color.RGBA
	Size      float64
}

type ParticleSystem struct {
	*BaseEntity
	Particles     []ParticleData
	ParticleColor color.RGBA
	ParticleSize  float64
	ParticleCount int
}

func NewParticleSystem(x, y float64, c color.RGBA, size float64, count int) *ParticleSystem {
	ps := &ParticleSystem{
		BaseEntity:    NewBaseEntity(PARTICLE, x, y),
		ParticleColor: c,
		ParticleSize:  size,
		ParticleCount: count,
	}

	for i := 0; i < count; i++ {
		ps.Particles = append(ps.Particles, ParticleData{
			X: x, Y: y,
			Dx: rand.Float64()*200 - 100,
			Dy: rand.Float64()*200 - 100,
			Life: rand.Float64()*1.0 + 0.5,
			MaxLife: rand.Float64()*1.0 + 0.5,
			Color: c,
			Size: size,
		})
	}

	ps.Lifetime = 1.5
	return ps
}

func (ps *ParticleSystem) Update(deltaTime float64) {
	ps.BaseEntity.Update(deltaTime)

	// Update particles
	for i := range ps.Particles {
		p := &ps.Particles[i]
		p.X += p.Dx * deltaTime
		p.Y += p.Dy * deltaTime
		p.Life -= deltaTime
		p.Dy += 100.0 * deltaTime // Gravity
	}

	// Remove dead particles
	i := 0
	for _, p := range ps.Particles {
		if p.Life > 0 {
			ps.Particles[i] = p
			i++
		}
	}
	ps.Particles = ps.Particles[:i]

	if len(ps.Particles) == 0 {
		ps.Active = false
	}
}

func (ps *ParticleSystem) Render(renderer *sdl.Renderer) {
	for _, p := range ps.Particles {
		alpha := p.Life / p.MaxLife
		renderer.SetDrawColor(
			ps.ParticleColor.R,
			ps.ParticleColor.G,
			ps.ParticleColor.B,
			uint8(float64(ps.ParticleColor.A)*alpha),
		)

		rect := sdl.FRect{
			X: float32(p.X - p.Size/2),
			Y: float32(p.Y - p.Size/2),
			W: float32(p.Size),
			H: float32(p.Size),
		}
		renderer.FillRectF(&rect)
	}
}

// ==================== Game ====================
type Game struct {
	window           *sdl.Window
	renderer         *sdl.Renderer
	font             *ttf.Font
	state            GameState
	player           *Player
	entities         []Entity
	particles        []Entity
	keys             []bool
	mouseX, mouseY   int
	mousePressed     bool
	score            int
	highScore        int
	level            int
	enemiesRemaining int
	enemiesPerLevel  int
	spawnTimer       float64
	powerupSpawnTimer float64
	levelStartTime   float64
	rand             *rand.Rand
}

func NewGame() *Game {
	// Initialize SDL
	if err := sdl.Init(sdl.INIT_VIDEO | sdl.INIT_AUDIO); err != nil {
		log.Fatal("SDL initialization failed:", err)
	}

	// Initialize TTF
	if err := ttf.Init(); err != nil {
		log.Fatal("TTF initialization failed:", err)
	}

	// Initialize Mixer
	if err := mix.Init(mix.INIT_MP3 | mix.INIT_OGG); err != nil {
		log.Printf("Mixer initialization warning: %v", err)
	}
	if err := mix.OpenAudio(44100, mix.DEFAULT_FORMAT, 2, 2048); err != nil {
		log.Printf("Audio open warning: %v", err)
	}

	// Create window
	window, err := sdl.CreateWindow(
		"Space Defender - Go",
		sdl.WINDOWPOS_CENTERED,
		sdl.WINDOWPOS_CENTERED,
		SCREEN_WIDTH,
		SCREEN_HEIGHT,
		sdl.WINDOW_SHOWN,
	)
	if err != nil {
		log.Fatal("Window creation failed:", err)
	}

	// Create renderer
	renderer, err := sdl.CreateRenderer(window, -1,
		sdl.RENDERER_ACCELERATED|sdl.RENDERER_PRESENTVSYNC)
	if err != nil {
		log.Fatal("Renderer creation failed:", err)
	}

	// Load font
	font, err := ttf.OpenFont("DejaVuSans.ttf", 24)
	if err != nil {
		// Try fallback font
		font, err = ttf.OpenFont("/usr/share/fonts/truetype/noto/NotoSans-Regular.ttf", 24)
		if err != nil {
			log.Printf("Font loading warning: %v", err)
			font = nil
		}
	}

	game := &Game{
		window:           window,
		renderer:         renderer,
		font:             font,
		state:            MAIN_MENU,
		keys:             make([]bool, sdl.NUM_SCANCODES),
		score:            0,
		highScore:        0,
		level:            1,
		enemiesPerLevel:  10,
		rand:             rand.New(rand.NewSource(time.Now().UnixNano())),
	}

	game.ResetGame()
	return game
}

func (g *Game) ResetGame() {
	g.player = NewPlayer(SCREEN_WIDTH/2, SCREEN_HEIGHT-100)
	g.entities = make([]Entity, 0)
	g.particles = make([]Entity, 0)
	g.score = 0
	g.level = 1
	g.enemiesRemaining = g.enemiesPerLevel
	g.spawnTimer = 0
	g.powerupSpawnTimer = 0
	g.levelStartTime = float64(sdl.GetTicks()) / 1000.0
	g.state = PLAYING
}

func (g *Game) SpawnEnemy() {
	var eType EntityType

	if g.level < 3 {
		eType = ENEMY_BASIC
	} else if g.level < 6 {
		// ENEMY_BASIC or ENEMY_SHOOTER
		if g.rand.Intn(2) == 0 {
			eType = ENEMY_BASIC
		} else {
			eType = ENEMY_SHOOTER
		}
	} else {
		// All types
		types := []EntityType{ENEMY_BASIC, ENEMY_SHOOTER, ENEMY_TANK}
		eType = types[g.rand.Intn(len(types))]
	}

	x := g.rand.Float64() * SCREEN_WIDTH
	if x < 50 {
		x = 50
	} else if x > SCREEN_WIDTH-50 {
		x = SCREEN_WIDTH - 50
	}

	g.entities = append(g.entities, NewEnemy(eType, x, -50))
	g.enemiesRemaining--
}

func (g *Game) SpawnPowerUp(x, y float64) {
	upgradeTypes := []UpgradeType{HEALTH, FIRE_RATE, DAMAGE, SPEED, SPECIAL}
	upgradeType := upgradeTypes[g.rand.Intn(len(upgradeTypes))]
	g.entities = append(g.entities, NewPowerUp(x, y, upgradeType))
}

func (g *Game) SpawnExplosion(x, y float64, c color.RGBA) {
	g.particles = append(g.particles, NewParticleSystem(x, y, c, 8, 30))
}

func (g *Game) HandleInput() {
	for event := sdl.PollEvent(); event != nil; event = sdl.PollEvent() {
		switch e := event.(type) {
		case *sdl.QuitEvent:
			g.state = GAME_OVER

		case *sdl.KeyboardEvent:
			if e.Keysym.Scancode < sdl.NUM_SCANCODES {
				g.keys[e.Keysym.Scancode] = e.Type == sdl.KEYDOWN

				if e.Keysym.Sym == sdl.K_ESCAPE && e.Type == sdl.KEYDOWN {
					if g.state == PLAYING {
						g.state = PAUSED
					} else if g.state == PAUSED {
						g.state = PLAYING
					}
				}

				if (e.Keysym.Sym == sdl.K_RETURN || e.Keysym.Sym == sdl.K_SPACE) && e.Type == sdl.KEYDOWN {
					if g.state == MAIN_MENU || g.state == GAME_OVER {
						g.ResetGame()
					} else if g.state == LEVEL_COMPLETE {
						g.level++
						g.enemiesRemaining = g.enemiesPerLevel + g.level*2
						g.levelStartTime = float64(sdl.GetTicks()) / 1000.0
						g.state = PLAYING
					}
				}
			}

		case *sdl.MouseMotionEvent:
			g.mouseX = int(e.X)
			g.mouseY = int(e.Y)

		case *sdl.MouseButtonEvent:
			if e.Button == sdl.BUTTON_LEFT {
				g.mousePressed = e.Type == sdl.MOUSEBUTTONDOWN
			}
		}
	}

	// Player control
	if g.state == PLAYING && g.player != nil {
		dx, dy := 0.0, 0.0
		if g.keys[sdl.SCANCODE_W] || g.keys[sdl.SCANCODE_UP] {
			dy -= 1
		}
		if g.keys[sdl.SCANCODE_S] || g.keys[sdl.SCANCODE_DOWN] {
			dy += 1
		}
		if g.keys[sdl.SCANCODE_A] || g.keys[sdl.SCANCODE_LEFT] {
			dx -= 1
		}
		if g.keys[sdl.SCANCODE_D] || g.keys[sdl.SCANCODE_RIGHT] {
			dx += 1
		}

		// Normalize diagonal movement
		if dx != 0 && dy != 0 {
			dx *= 0.7071 // 1/√2
			dy *= 0.7071
		}

		g.player.Move(dx, dy)
		g.player.RotateTo(float64(g.mouseX), float64(g.mouseY))

		// Auto shooting
		if g.mousePressed {
			bullets := g.player.Fire()
			for _, bullet := range bullets {
				g.entities = append(g.entities, bullet)
			}
		}
	}
}

func (g *Game) Update(deltaTime float64) {
	if g.state != PLAYING || g.player == nil {
		return
	}

	// Update player
	g.player.Update(deltaTime)
	if !g.player.Health.IsAlive() {
		g.state = GAME_OVER
		if g.score > g.highScore {
			g.highScore = g.score
		}
		return
	}

	// Update entities
	for _, entity := range g.entities {
		entity.Update(deltaTime)
	}

	// Update particles
	for _, particle := range g.particles {
		particle.Update(deltaTime)
	}

	// Spawn enemies
	g.spawnTimer += deltaTime
	if g.spawnTimer >= 1.0 && g.enemiesRemaining > 0 {
		g.SpawnEnemy()
		g.spawnTimer = 0
	}

	// Spawn powerups
	g.powerupSpawnTimer += deltaTime
	if g.powerupSpawnTimer >= 10.0 {
		if g.rand.Float64() < 0.3 { // 30% chance
			g.SpawnPowerUp(g.rand.Float64()*SCREEN_WIDTH, 50)
		}
		g.powerupSpawnTimer = 0
	}

	// Check collisions
	g.CheckCollisions()

	// Clean up inactive entities
	g.entities = g.FilterActive(g.entities)
	g.particles = g.FilterActive(g.particles)

	// Check level completion
	if g.enemiesRemaining <= 0 {
		enemyFound := false
		for _, entity := range g.entities {
			t := entity.GetType()
			if t == ENEMY_BASIC || t == ENEMY_SHOOTER || t == ENEMY_TANK {
				enemyFound = true
				break
			}
		}

		if !enemyFound {
			g.state = LEVEL_COMPLETE
			g.player.Coins += g.level * 100
		}
	}
}

func (g *Game) FilterActive(entities []Entity) []Entity {
	result := make([]Entity, 0, len(entities))
	for _, entity := range entities {
		if entity.IsActive() {
			result = append(result, entity)
		}
	}
	return result
}

func (g *Game) CheckCollisions() {
	// Player bullets vs enemies
	for _, bullet := range g.entities {
		if bullet.GetType() != BULLET_PLAYER {
			continue
		}

		for _, enemy := range g.entities {
			t := enemy.GetType()
			if t != ENEMY_BASIC && t != ENEMY_SHOOTER && t != ENEMY_TANK {
				continue
			}

			if bullet.CollidesWith(enemy) {
				if e, ok := enemy.(*Enemy); ok {
					e.Health.TakeDamage(bullet.(*Bullet).Damage)
				}

				bullet.SetActive(false)
				g.SpawnExplosion(
					bullet.GetTransform().X,
					bullet.GetTransform().Y,
					color.RGBA{255, 255, 100, 255},
				)

				if e, ok := enemy.(*Enemy); ok && !e.Health.IsAlive() {
					g.score += e.Points
					g.SpawnExplosion(
						e.GetTransform().X,
						e.GetTransform().Y,
						color.RGBA{255, 200, 0, 255},
					)

					// Powerup drop chance
					if g.rand.Float64() < 0.2 { // 20% chance
						g.SpawnPowerUp(e.GetTransform().X, e.GetTransform().Y)
					}
				}
				break
			}
		}
	}

	// Enemy bullets vs player
	for _, bullet := range g.entities {
		if bullet.GetType() != BULLET_ENEMY {
			continue
		}

		if bullet.CollidesWith(g.player) {
			g.player.Health.TakeDamage(bullet.(*Bullet).Damage)
			bullet.SetActive(false)
			g.SpawnExplosion(
				bullet.GetTransform().X,
				bullet.GetTransform().Y,
				color.RGBA{255, 100, 100, 255},
			)
		}
	}

	// Enemies vs player
	for _, enemy := range g.entities {
		t := enemy.GetType()
		if t != ENEMY_BASIC && t != ENEMY_SHOOTER && t != ENEMY_TANK {
			continue
		}

		if enemy.CollidesWith(g.player) {
			g.player.Health.TakeDamage(20)
			if e, ok := enemy.(*Enemy); ok {
				e.Health.TakeDamage(50)
			}
			g.SpawnExplosion(
				enemy.GetTransform().X,
				enemy.GetTransform().Y,
				color.RGBA{255, 100, 0, 255},
			)
		}
	}

	// Powerups vs player
	for _, powerup := range g.entities {
		if powerup.GetType() != POWERUP {
			continue
		}

		if powerup.CollidesWith(g.player) {
			if p, ok := powerup.(*PowerUp); ok {
				g.player.AddUpgrade(p.UpgradeType)
			}
			powerup.SetActive(false)
			g.SpawnExplosion(
				powerup.GetTransform().X,
				powerup.GetTransform().Y,
				color.RGBA{255, 255, 255, 255},
			)
		}
	}
}

// Starfield drawing variables
var stars []sdl.FPoint
var starsInitialized bool = false

func (g *Game) DrawStarfield() {
	if !starsInitialized {
		for i := 0; i < 200; i++ {
			stars = append(stars, sdl.FPoint{
				X: float32(g.rand.Float64() * SCREEN_WIDTH),
				Y: float32(g.rand.Float64() * SCREEN_HEIGHT),
			})
		}
		starsInitialized = true
	}

	// Draw stars
	for _, star := range stars {
		brightness := 150 + int(50*math.Sin(float64(sdl.GetTicks())*0.001+float64(star.X)*0.01))
		if brightness > 255 {
			brightness = 255
		}
		g.renderer.SetDrawColor(uint8(brightness), uint8(brightness), uint8(brightness), 255)
		g.renderer.DrawPoint(int32(star.X), int32(star.Y))
	}
}

func (g *Game) DrawText(text string, x, y int, c color.RGBA, centered bool, fontSize ...int) {
	if g.font == nil {
		return
	}

	// Use default font size if not specified
	// fsize := 24
	if len(fontSize) > 0 {
		// fsize = fontSize[0]
	}

	// Create font surface
	surface, err := g.font.RenderUTF8Blended(text, sdl.Color(c))
	if err != nil {
		return
	}
	defer surface.Free()

	// Create texture
	texture, err := g.renderer.CreateTextureFromSurface(surface)
	if err != nil {
		return
	}
	defer texture.Destroy()

	// Calculate position
	_, _, w, h, _ := texture.Query()
	dstRect := sdl.Rect{
		X: int32(x),
		Y: int32(y),
		W: w,
		H: h,
	}
	if centered {
		dstRect.X -= w / 2
		dstRect.Y -= h / 2
	}

	g.renderer.Copy(texture, nil, &dstRect)
}

func (g *Game) DrawUI() {
	// Draw health bar
	g.renderer.SetDrawColor(255, 0, 0, 255)
	healthBg := sdl.FRect{X: 20, Y: 20, W: 200, H: 20}
	g.renderer.DrawRectF(&healthBg)

	healthRatio := float32(g.player.Health.Current) / float32(g.player.Health.Max)
	g.renderer.SetDrawColor(0, 255, 0, 255)
	healthBar := sdl.FRect{X: 21, Y: 21, W: 198 * healthRatio, H: 18}
	g.renderer.FillRectF(&healthBar)

	// Draw score
	g.DrawText(fmt.Sprintf("Score: %d", g.score), 20, 50, color.RGBA{255, 255, 255, 255}, false)
	g.DrawText(fmt.Sprintf("High Score: %d", g.highScore), 20, 80, color.RGBA{255, 255, 255, 255}, false)
	g.DrawText(fmt.Sprintf("Level: %d", g.level), 20, 110, color.RGBA{255, 255, 255, 255}, false)
	g.DrawText(fmt.Sprintf("Coins: %d", g.player.Coins), 20, 140, color.RGBA{255, 215, 0, 255}, false)

	// Draw weapon info
	weaponName := ""
	switch g.player.Weapon.Type {
	case BASIC:
		weaponName = "Basic"
	case SPREAD:
		weaponName = "Spread"
	case LASER:
		weaponName = "Laser"
	}
	g.DrawText("Weapon: "+weaponName, SCREEN_WIDTH-200, 20, color.RGBA{255, 255, 255, 255}, false)

	// Draw upgrades
	y := 50
	for _, upgrade := range g.player.Upgrades {
		upgradeText := ""
		switch upgrade {
		case HEALTH:
			upgradeText = "Health+"
		case FIRE_RATE:
			upgradeText = "Fire Rate+"
		case DAMAGE:
			upgradeText = "Damage+"
		case SPEED:
			upgradeText = "Speed+"
		case SPECIAL:
			upgradeText = "Special"
		}
		g.DrawText(upgradeText, SCREEN_WIDTH-200, y, color.RGBA{100, 255, 100, 255}, false)
		y += 25
	}

	// Draw remaining enemies
	g.DrawText(fmt.Sprintf("Enemies: %d", g.enemiesRemaining),
		SCREEN_WIDTH/2-50, 20, color.RGBA{255, 255, 255, 255}, false)
}

func (g *Game) DrawMenu() {
	// Semi-transparent background
	g.renderer.SetDrawColor(0, 0, 0, 200)
	bg := sdl.FRect{
		X: SCREEN_WIDTH/4, Y: SCREEN_HEIGHT/4,
		W: SCREEN_WIDTH/2, H: SCREEN_HEIGHT/2,
	}
	g.renderer.FillRectF(&bg)

	// Title
	g.DrawText("SPACE DEFENDER", SCREEN_WIDTH/2, SCREEN_HEIGHT/3,
		color.RGBA{0, 200, 255, 255}, true, 48)

	// Menu options
	g.DrawText("Press SPACE to Start", SCREEN_WIDTH/2, SCREEN_HEIGHT/2,
		color.RGBA{255, 255, 255, 255}, true)
	g.DrawText("WASD or ARROWS to Move", SCREEN_WIDTH/2, SCREEN_HEIGHT/2+40,
		color.RGBA{200, 200, 200, 255}, true)
	g.DrawText("Mouse to Aim and Shoot", SCREEN_WIDTH/2, SCREEN_HEIGHT/2+70,
		color.RGBA{200, 200, 200, 255}, true)
	g.DrawText("ESC to Pause", SCREEN_WIDTH/2, SCREEN_HEIGHT/2+100,
		color.RGBA{200, 200, 200, 255}, true)

	g.DrawText("Collect Powerups to Upgrade!", SCREEN_WIDTH/2, SCREEN_HEIGHT/2+150,
		color.RGBA{255, 215, 0, 255}, true)
}

func (g *Game) DrawPauseScreen() {
	g.renderer.SetDrawColor(0, 0, 0, 150)
	g.renderer.FillRect(nil)

	g.DrawText("GAME PAUSED", SCREEN_WIDTH/2, SCREEN_HEIGHT/2-50,
		color.RGBA{255, 255, 255, 255}, true, 36)
	g.DrawText("Press ESC to Continue", SCREEN_WIDTH/2, SCREEN_HEIGHT/2,
		color.RGBA{200, 200, 200, 255}, true)
}

func (g *Game) DrawGameOver() {
	g.renderer.SetDrawColor(0, 0, 0, 200)
	bg := sdl.FRect{
		X: SCREEN_WIDTH/4, Y: SCREEN_HEIGHT/4,
		W: SCREEN_WIDTH/2, H: SCREEN_HEIGHT/2,
	}
	g.renderer.FillRectF(&bg)

	g.DrawText("GAME OVER", SCREEN_WIDTH/2, SCREEN_HEIGHT/3,
		color.RGBA{255, 50, 50, 255}, true, 48)
	g.DrawText(fmt.Sprintf("Final Score: %d", g.score), SCREEN_WIDTH/2, SCREEN_HEIGHT/2,
		color.RGBA{255, 255, 255, 255}, true)
	g.DrawText(fmt.Sprintf("High Score: %d", g.highScore), SCREEN_WIDTH/2, SCREEN_HEIGHT/2+40,
		color.RGBA{255, 215, 0, 255}, true)
	g.DrawText("Press SPACE to Restart", SCREEN_WIDTH/2, SCREEN_HEIGHT/2+100,
		color.RGBA{255, 255, 255, 255}, true)
}

func (g *Game) DrawLevelComplete() {
	g.renderer.SetDrawColor(0, 0, 0, 200)
	bg := sdl.FRect{
		X: SCREEN_WIDTH/4, Y: SCREEN_HEIGHT/4,
		W: SCREEN_WIDTH/2, H: SCREEN_HEIGHT/2,
	}
	g.renderer.FillRectF(&bg)

	g.DrawText("LEVEL COMPLETE!", SCREEN_WIDTH/2, SCREEN_HEIGHT/3,
		color.RGBA{0, 255, 100, 255}, true, 48)
	g.DrawText(fmt.Sprintf("Coins Earned: %d", g.level*100), SCREEN_WIDTH/2, SCREEN_HEIGHT/2,
		color.RGBA{255, 215, 0, 255}, true)
	g.DrawText(fmt.Sprintf("Next Level: %d", g.level+1), SCREEN_WIDTH/2, SCREEN_HEIGHT/2+40,
		color.RGBA{255, 255, 255, 255}, true)
	g.DrawText("Press SPACE to Continue", SCREEN_WIDTH/2, SCREEN_HEIGHT/2+100,
		color.RGBA{255, 255, 255, 255}, true)
}

func (g *Game) Render() {
	// Clear screen
	g.renderer.SetDrawColor(0, 0, 20, 255)
	g.renderer.Clear()

	// Draw starfield background
	g.DrawStarfield()

	// Draw entities
	for _, entity := range g.entities {
		entity.Render(g.renderer)
	}

	// Draw particles
	for _, particle := range g.particles {
		particle.Render(g.renderer)
	}

	// Draw player
	if g.player != nil {
		g.player.Render(g.renderer)
	}

	// Draw UI
	g.DrawUI()

	// Draw menu/game state
	switch g.state {
	case MAIN_MENU:
		g.DrawMenu()
	case PAUSED:
		g.DrawPauseScreen()
	case GAME_OVER:
		g.DrawGameOver()
	case LEVEL_COMPLETE:
		g.DrawLevelComplete()
	}

	g.renderer.Present()
}

func (g *Game) Run() {
	lastTime := float64(sdl.GetTicks()) / 1000.0

	running := true
	for running {
		frameStart := sdl.GetTicks()

		// Calculate delta time
		currentTime := float64(sdl.GetTicks()) / 1000.0
		deltaTime := currentTime - lastTime
		lastTime = currentTime

		// Limit delta time
		if deltaTime > 0.1 {
			deltaTime = 0.1
		}

		g.HandleInput()
		g.Update(deltaTime)
		g.Render()

		// Control frame rate
		frameTime := sdl.GetTicks() - frameStart
		if frameTime < FRAME_DELAY {
			sdl.Delay(FRAME_DELAY - frameTime)
		}

		// Check for exit
		if g.state == GAME_OVER && g.keys[sdl.SCANCODE_ESCAPE] {
			break
		}
	}
}

func (g *Game) Cleanup() {
	if g.font != nil {
		g.font.Close()
	}
	if g.renderer != nil {
		g.renderer.Destroy()
	}
	if g.window != nil {
		g.window.Destroy()
	}
	mix.CloseAudio()
	ttf.Quit()
	sdl.Quit()
}

func main() {
	rand.Seed(time.Now().UnixNano())
	
	game := NewGame()
	defer game.Cleanup()
	
	game.Run()
}
