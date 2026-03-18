package worldViewManager

import (
	"TTK4145_HEIS/elevio"
	"TTK4145_HEIS/network/peers"
	"TTK4145_HEIS/singleElevator"
	"fmt"
)

type RequestState int

const (
	rsUnknown     RequestState = -1
	rsNone        RequestState = 0
	rsUnconfirmed RequestState = 1
	rsConfirmed   RequestState = 2
)

type RequestMessage struct {
	State   RequestState
	AckList map[string]bool
}

type ElevatorStatus struct {
	Elevator    singleElevator.Elevator
	CabRequests []RequestMessage
}

type WorldView struct {
	ID             string
	ElevStatusList map[string]ElevatorStatus
	HallRequests   [][2]RequestMessage
}

func initRequestMessage() RequestMessage {
	return RequestMessage{
		State:   rsUnknown,
		AckList: make(map[string]bool),
	}
}

func initHallRequests(numFloors int) [][2]RequestMessage {
	HallRequests := make([][2]RequestMessage, numFloors)
	for floor := range HallRequests {
		HallRequests[floor][elevio.BtHallUp] = initRequestMessage()
		HallRequests[floor][elevio.BtHallDown] = initRequestMessage()
	}
	return HallRequests
}

func initCabRequests(numFloors int) []RequestMessage {
	CabRequests := make([]RequestMessage, numFloors)
	for floor := range CabRequests {
		CabRequests[floor] = initRequestMessage()
	}
	return CabRequests
}

func initElevatorStatus(numFloors int) ElevatorStatus {
	return ElevatorStatus{
		Elevator:    singleElevator.Elevator{},
		CabRequests: initCabRequests(numFloors),
	}
}

func InitializeWorldView(id string) WorldView {
	numFloors := singleElevator.ElevNumberFloors

	worldView := WorldView{
		ID:             id,
		ElevStatusList: make(map[string]ElevatorStatus),
		HallRequests:   initHallRequests(numFloors),
	}

	worldView.ElevStatusList[id] = initElevatorStatus(numFloors)
	return worldView
}

func updateRequestState(localRequest, receivedRequest RequestMessage, myID string, alivePeers []string) RequestMessage {
	if localRequest.AckList == nil {
		localRequest.AckList = make(map[string]bool)
	}

	switch localRequest.State {

	case rsUnknown:
		localRequest.State = receivedRequest.State

	case rsNone:
		if receivedRequest.State == rsUnconfirmed {
			localRequest.State = rsUnconfirmed
		}

	case rsUnconfirmed:
		if receivedRequest.State == rsConfirmed {
			localRequest.State = rsConfirmed

		} else if receivedRequest.State == rsUnconfirmed {
			for id, acknowledged := range receivedRequest.AckList {
				if acknowledged {
					localRequest.AckList[id] = true
				}
			}
			localRequest.AckList[myID] = true
		}

		// Barrier: Unconfirmed → Confirmed
		if allAcknowledged(localRequest.AckList, alivePeers) {
			localRequest.State = rsConfirmed
			localRequest.AckList = make(map[string]bool)
		}

	case rsConfirmed:
		if receivedRequest.State == rsNone {
			localRequest.State = rsNone
		}
	}

	return localRequest
}

func mergeWorldViews(localWorldView *WorldView, receivedWorldView WorldView, alivePeers []string) {
	for floor := range localWorldView.HallRequests {
		for button := 0; button < 2; button++ {
			localWorldView.HallRequests[floor][button] = updateRequestState(
				localWorldView.HallRequests[floor][button],
				receivedWorldView.HallRequests[floor][button],
				localWorldView.ID,
				alivePeers,
			)
		}
	}

	for id, receivedStatus := range receivedWorldView.ElevStatusList {
		localStatus, exists := localWorldView.ElevStatusList[id]
		if !exists {
			localWorldView.ElevStatusList[id] = receivedStatus
			continue
		}

		if id != localWorldView.ID {
			localStatus.Elevator = receivedStatus.Elevator
		}

		for floor := range localStatus.CabRequests {
			localStatus.CabRequests[floor] = updateRequestState(
				localStatus.CabRequests[floor],
				receivedStatus.CabRequests[floor],
				localWorldView.ID,
				alivePeers,
			)
		}

		localWorldView.ElevStatusList[id] = localStatus
	}
}

func confirmLocalRequests(localWorldView *WorldView, myID string) {
	for floor := range localWorldView.HallRequests {
		for button := 0; button < 2; button++ {
			localWorldView.HallRequests[floor][button] = updateRequestState(
				localWorldView.HallRequests[floor][button],
				localWorldView.HallRequests[floor][button],
				myID,
				[]string{},
			)
		}
	}

	status := localWorldView.ElevStatusList[myID]
	for floor := range status.CabRequests {
		status.CabRequests[floor] = updateRequestState(
			status.CabRequests[floor],
			status.CabRequests[floor],
			myID,
			[]string{},
		)
	}
	localWorldView.ElevStatusList[myID] = status
}

func resetLocalRequests(localWorldView *WorldView, myID string) {
	for floor := range localWorldView.HallRequests {
		for button := 0; button < 2; button++ {
			state := localWorldView.HallRequests[floor][button].State
			if state == rsNone {
				localWorldView.HallRequests[floor][button].State = rsUnknown
			} else if state == rsConfirmed {
				localWorldView.HallRequests[floor][button].State = rsUnconfirmed
				localWorldView.HallRequests[floor][button].AckList = map[string]bool{myID: true}
			}
		}
	}

	status := localWorldView.ElevStatusList[myID]
	for floor := range status.CabRequests {
		state := status.CabRequests[floor].State
		if state == rsNone {
			status.CabRequests[floor].State = rsUnknown
		} else if state == rsConfirmed {
			status.CabRequests[floor].State = rsUnconfirmed
			status.CabRequests[floor].AckList = map[string]bool{myID: true}
		}
	}
	localWorldView.ElevStatusList[myID] = status
}

func localWorldViewButtonPressed(localWorldView *WorldView, buttonEvent elevio.ButtonEvent) {
	if buttonEvent.Button == elevio.BtCab {
		status := localWorldView.ElevStatusList[localWorldView.ID]
		request := status.CabRequests[buttonEvent.Floor]
		if request.State == rsNone || request.State == rsUnknown {
			request.State = rsUnconfirmed
			request.AckList = map[string]bool{localWorldView.ID: true}
			status.CabRequests[buttonEvent.Floor] = request
			localWorldView.ElevStatusList[localWorldView.ID] = status
		}
	} else {
		request := localWorldView.HallRequests[buttonEvent.Floor][buttonEvent.Button]
		if request.State == rsNone || request.State == rsUnknown {
			request.State = rsUnconfirmed
			request.AckList = map[string]bool{localWorldView.ID: true}
			localWorldView.HallRequests[buttonEvent.Floor][buttonEvent.Button] = request
		}
	}
}

func localRequestCompleted(localWorldView *WorldView, buttonEvent elevio.ButtonEvent) {
	if buttonEvent.Button == elevio.BtCab {
		status := localWorldView.ElevStatusList[localWorldView.ID]
		request := status.CabRequests[buttonEvent.Floor]
		if request.State == rsConfirmed {
			request.State = rsNone
			status.CabRequests[buttonEvent.Floor] = request
			localWorldView.ElevStatusList[localWorldView.ID] = status
		}
	} else {
		request := localWorldView.HallRequests[buttonEvent.Floor][buttonEvent.Button]
		if request.State == rsConfirmed {
			request.State = rsNone
			localWorldView.HallRequests[buttonEvent.Floor][buttonEvent.Button] = request
		}
	}
}

func extractSingleElevatorRequests(localWorldView WorldView, CostFunctionOutput map[string][][2]bool) singleElevator.Requests {
	var mergedRequests singleElevator.Requests

	assignedHall := CostFunctionOutput[localWorldView.ID]
	for floor, hallButton := range assignedHall {
		mergedRequests[floor][elevio.BtHallUp] = hallButton[0]
		mergedRequests[floor][elevio.BtHallDown] = hallButton[1]
	}

	elevStatus := localWorldView.ElevStatusList[localWorldView.ID]
	for floor, request := range elevStatus.CabRequests {
		mergedRequests[floor][elevio.BtCab] = request.State == rsConfirmed
	}

	return mergedRequests
}

func FindAlivePeers(peerUpdateCh <-chan peers.PeerUpdate, peerIDsCh chan<- []string) {
	for update := range peerUpdateCh {
		fmt.Printf("Peer update:\n")
		fmt.Printf("  Peers:    %q\n", update.Peers)
		fmt.Printf("  New:      %q\n", update.New)
		fmt.Printf("  Lost:     %q\n", update.Lost)

		peerIDsCh <- update.Peers
	}
}

func allAcknowledged(ackList map[string]bool, alivePeers []string) bool {
	for _, id := range alivePeers {
		if !ackList[id] {
			return false
		}
	}
	return true
}

func isOffline(alivePeers []string) bool {
	if len(alivePeers) == 0 {
		return true
	}
	return false
}

func setLights(localWorldView WorldView) {
	for floor, hallBtn := range localWorldView.HallRequests {
		elevio.SetButtonLamp(
			elevio.BtHallUp,
			floor,
			hallBtn[elevio.BtHallUp].State == rsConfirmed,
		)
		elevio.SetButtonLamp(
			elevio.BtHallDown,
			floor,
			hallBtn[elevio.BtHallDown].State == rsConfirmed,
		)
	}

	if elevStatus, ok := localWorldView.ElevStatusList[localWorldView.ID]; ok {
		for floor, cab := range elevStatus.CabRequests {
			elevio.SetButtonLamp(
				elevio.BtCab,
				floor,
				cab.State == rsConfirmed,
			)
		}
	}
}
