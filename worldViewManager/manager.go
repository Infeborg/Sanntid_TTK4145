package worldViewManager

import (
	"TTK4145_HEIS/elevio"
	"TTK4145_HEIS/singleElevator"
	"fmt"
	"time"
)

func WorldViewManager(
	myID string,
	worldViewTXCh chan<- WorldView,
	worldViewRXCh <-chan WorldView,
	requestsCh chan<- singleElevator.Requests,
	buttonPressedCh <-chan elevio.ButtonEvent,
	requestsCompletedCh <-chan elevio.ButtonEvent,
	elevStateCh <-chan singleElevator.Elevator,
	peersIDCh <-chan []string,
) {
	localWorldView := InitializeWorldView(myID)
	alivePeerIDs := []string{myID}

	broadcastTicker := time.NewTicker(25 * time.Millisecond)
	var previousRequests singleElevator.Requests

	for {
		select {

		case peerIDs := <-peersIDCh:
			fmt.Printf("[WVM] Alive peers updated: %v\n", peerIDs)

			if isOffline(alivePeerIDs) && len(peerIDs) > 0 {
				resetLocalRequests(&localWorldView, myID)
			}

			alivePeerIDs = peerIDs

		case buttonPressed := <-buttonPressedCh:
			localWorldViewButtonPressed(&localWorldView, buttonPressed)
			setLights(localWorldView)

		case requestComplete := <-requestsCompletedCh:
			localRequestCompleted(&localWorldView, requestComplete)
			setLights(localWorldView)

		case elevState := <-elevStateCh:
			status := localWorldView.ElevStatusList[myID]
			status.Elevator = elevState
			localWorldView.ElevStatusList[myID] = status

		case recievedWorldView := <-worldViewRXCh:
			mergeWorldViews(&localWorldView, recievedWorldView, alivePeerIDs)
			costFunctionOutput := runCostFunction(localWorldView, alivePeerIDs)
			requests := extractSingleElevatorRequests(localWorldView, costFunctionOutput)

			if requests != previousRequests {
				requestsCh <- requests
				previousRequests = requests
			}

		case <-broadcastTicker.C:
			if !isOffline(alivePeerIDs) {
				worldViewTXCh <- DeepCopyWorldView(localWorldView)
			} else {
				confirmLocalRequests(&localWorldView, myID)
				costFunctionOutput := runCostFunction(localWorldView, alivePeerIDs)
				requests := extractSingleElevatorRequests(localWorldView, costFunctionOutput)
				if requests != previousRequests {
					requestsCh <- requests
					previousRequests = requests
				}
			}
		}

		setLights(localWorldView)
	}
}
