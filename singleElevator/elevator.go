package singleElevator

import (
	"TTK4145_HEIS/elevio"
	"time"
)

const (
	ElevNumberFloors  = 4
	ElevNumberButtons = 3
	BufferSize        = 100

	doorOpenDuration = 3 * time.Second
	motorStopTimeout = 4 * time.Second

	BcastPort = 13998
	PeersPort = 13999
)

type ElevatorBehavior int

const (
	EBIdle     ElevatorBehavior = 0
	EBDoorOpen ElevatorBehavior = 1
	EBMoving   ElevatorBehavior = 2
)

type Elevator struct {
	Floor       int
	Direction   elevio.MotorDirection
	Unavailable bool
	Behaviour   ElevatorBehavior
}