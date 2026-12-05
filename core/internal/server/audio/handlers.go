package audio

import (
	"encoding/json"
	"fmt"

	"github.com/duxlabs-dev/dux-go/ipc"
	"github.com/duxlabs-dev/dux-go/ipc/params"
)

func HandleRequest(conn *ipc.ConnWriter, req ipc.Request, manager *Manager) {
	switch req.Method {
	case "audio.getState":
		conn.Respond(req.ID, manager.GetState())
	case "audio.combinedOutput.setEnabled":
		enabled, err := params.Bool(req.Params, "enabled")
		if err != nil {
			conn.RespondError(req.ID, err.Error())
			return
		}
		respond(conn, req, manager, manager.SetCombinedOutputEnabled(enabled))
	case "audio.combinedOutput.setMembers":
		members, err := parseMembers(req.Params)
		if err != nil {
			conn.RespondError(req.ID, err.Error())
			return
		}
		respond(conn, req, manager, manager.SetCombinedOutputMembers(members))
	default:
		conn.RespondError(req.ID, fmt.Sprintf("unknown method: %s", req.Method))
	}
}

func respond(conn *ipc.ConnWriter, req ipc.Request, manager *Manager, err error) {
	if err != nil {
		conn.RespondError(req.ID, err.Error())
		return
	}
	conn.Respond(req.ID, manager.GetState())
}

func parseMembers(p map[string]any) ([]Member, error) {
	raw, ok := params.Any(p, "members")
	if !ok {
		return nil, fmt.Errorf("missing or invalid 'members' parameter")
	}
	data, err := json.Marshal(raw)
	if err != nil {
		return nil, err
	}
	var members []Member
	if err := json.Unmarshal(data, &members); err != nil {
		return nil, fmt.Errorf("invalid 'members' parameter: %w", err)
	}
	return members, nil
}
