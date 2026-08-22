package main

type GameBoy struct {
	Bus *Bus
	CPU *CPU
}

func NewGameBoy(cart *Cartridge) *GameBoy {
	bus := &Bus{Cart: cart}
	return &GameBoy{Bus: bus, CPU: NewCPU(bus)}
}
