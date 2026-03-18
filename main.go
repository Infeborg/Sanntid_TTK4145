package main

import (
	"TTK4145_HEIS/elevio"
	"TTK4145_HEIS/network/bcast"
	"TTK4145_HEIS/network/peers"
	"TTK4145_HEIS/singleElevator"
	"TTK4145_HEIS/worldViewManager"
	"flag"
)

func main() {

	id := flag.String("id", "default_id", "ID of this elevator")
	elevioPortFlag := flag.String("port", "15657", "Port for elevio")
	flag.Parse()

	elevatorID := *id

	elevio.Init("localhost:"+*elevioPortFlag, singleElevator.ElevNumberFloors)

	requestsCh := make(chan singleElevator.Requests, singleElevator.BufferSize)
	requestsCompletedCh := make(chan elevio.ButtonEvent, singleElevator.BufferSize)
	elevStateCh := make(chan singleElevator.Elevator, singleElevator.BufferSize)
	floorCh := make(chan int, singleElevator.BufferSize)
	obstructionCh := make(chan bool, singleElevator.BufferSize)
	buttonPressedCh := make(chan elevio.ButtonEvent, singleElevator.BufferSize)
	peerIDsCh := make(chan []string, singleElevator.BufferSize)

	go elevio.PollFloorSensor(floorCh)
	go elevio.PollObstructionSwitch(obstructionCh)
	go elevio.PollButtons(buttonPressedCh)

	peerTXEnable := make(chan bool)
	peerUpdateCh := make(chan peers.PeerUpdate)

	go peers.Transmitter(singleElevator.PeersPort, elevatorID, peerTXEnable)
	go peers.Receiver(singleElevator.PeersPort, peerUpdateCh)
	go worldViewManager.FindAlivePeers(peerUpdateCh, peerIDsCh)

	worldViewTXCh := make(chan worldViewManager.WorldView, singleElevator.BufferSize)
	worldViewRXCh := make(chan worldViewManager.WorldView, singleElevator.BufferSize)

	go bcast.Transmitter(singleElevator.BcastPort, worldViewTXCh)
	go bcast.Receiver(singleElevator.BcastPort, worldViewRXCh)

	go singleElevator.SingleElevatorFSM(requestsCh, floorCh, obstructionCh, requestsCompletedCh, elevStateCh)
	go worldViewManager.WorldViewManager(elevatorID, worldViewTXCh, worldViewRXCh, requestsCh, buttonPressedCh, requestsCompletedCh, elevStateCh, peerIDsCh)

	select {}
}
