package main

type GameBoy struct {
	Bus *Bus
}

func NewGameBoy(cart *Cartridge) *GameBoy {
	return &GameBoy{Bus: &Bus{Cart: cart}}
}
