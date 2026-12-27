package handlers

import (
	"bytes"
	"encoding/binary"
	"fmt"

	"Mugen/pkg/agent"
	"Mugen/pkg/common/parser"
	"Mugen/pkg/logger"
)

// handleTenguAgent handles HTTP requests from Tengu Linux agents.
// The protocol uses Big-Endian for agent->server data.
// The server responses use Little-Endian (via BuildTenguMessage).
func handleTenguAgent(Teamserver agent.TeamServer, Header agent.Header, ExternalIP string, ListenerName string) (bytes.Buffer, bool) {
	var (
		Agent    *agent.Agent
		Response bytes.Buffer
		err      error
	)

	if Teamserver.AgentExist(Header.AgentID) {
		Agent = Teamserver.AgentInstance(Header.AgentID)

		// Decrypt incoming body if the agent has a ChaCha20 key.
		// The key is persisted in SQLite; after a teamserver restart a missing key
		// used to skip decrypt, fail the parse, and still refresh health - so the
		// session looked alive while jobs never reached COMMAND_GET_JOB.
		if len(Agent.Encryption.ChaCha20Key) == 32 {
			decrypted, ok := agent.TenguDecryptInbound(Agent, Header.Data)
			if !ok {
				logger.Error(fmt.Sprintf("Tengu %s: failed to decrypt check-in", Agent.DisplayID))
				return Response, false
			}
			Header.Data = decrypted
		}

		if !Header.Data.CanIRead([]parser.ReadType{parser.ReadInt32, parser.ReadInt32}) {
			if len(Agent.Encryption.ChaCha20Key) != 32 {
				logger.Error(fmt.Sprintf("Tengu %s: missing ChaCha20Key after restore, cannot decrypt check-in", Agent.DisplayID))
			}
			return Response, false
		}

		Agent.UpdateLastCallback(Teamserver)

		Command   := uint32(Header.Data.ParseInt32())
		RequestID := uint32(Header.Data.ParseInt32())

		if Command == agent.COMMAND_GET_JOB {
			// Agent is polling for jobs.
			var payload []byte
			if !Agent.HasQueuedJobs() {
				noJob := []agent.Job{{Command: agent.COMMAND_NOJOB}}
				payload = agent.BuildTenguMessage(noJob)
			} else {
				jobs := Agent.GetQueuedJobs()
				payload = agent.BuildTenguMessage(jobs)
				Teamserver.TaskMarkSent(jobs)
			}

			// Encrypt response if the agent session is encrypted.
			if len(Agent.Encryption.ChaCha20Key) == 32 {
				enc, encErr := agent.TenguEncryptOutbound(Agent, payload)
				if encErr != nil {
					logger.Error("Tengu: failed to encrypt response: " + encErr.Error())
					return Response, false
				}
				_, err = Response.Write(enc)
			} else {
				_, err = Response.Write(payload)
			}
			if err != nil {
				logger.Error("Tengu: couldn't write job response: " + err.Error())
				return Response, false
			}
			return Response, true
		}

		// Agent is sending a task result.
		if Header.Data.CanIRead([]parser.ReadType{parser.ReadBytes}) {
			resultData := Header.Data.ParseBytes()
			resultParser := parser.NewParser(resultData)
			Agent.TenguTaskDispatch(RequestID, Command, resultParser, Teamserver)
		} else {
			// Some commands (like exit) send no data body.
			Agent.TenguTaskDispatch(RequestID, Command, parser.NewParser([]byte{}), Teamserver)
		}

	} else {
		if opened, ok := agent.TenguOpenInitBody(Teamserver.TenguInitPSK(), Header.Data); !ok {
			logger.Debug("Tengu: failed to decrypt INIT body")
			return Response, false
		} else {
			Header.Data = opened
		}

		// Not registered yet - expect DEMON_INIT (99).
		if !Header.Data.CanIRead([]parser.ReadType{parser.ReadInt32}) {
			logger.Debug("Tengu: not enough data for command read")
			return Response, false
		}

		Command := uint32(Header.Data.ParseInt32())

		if Command != agent.DEMON_INIT {
			logger.Debug(fmt.Sprintf("Tengu: expected INIT, got command %d", Command))
			return Response, false
		}

		// Skip RequestID (unused on INIT).
		if Header.Data.CanIRead([]parser.ReadType{parser.ReadInt32}) {
			Header.Data.ParseInt32()
		}

		Agent = agent.ParseTenguRegisterRequest(Header.AgentID, Header.Data, ExternalIP)
		if Agent == nil {
			logger.Error("Tengu: failed to parse register request")
			return Response, false
		}

		Agent.Info.MagicValue   = Header.MagicValue
		Agent.Info.Listener     = nil
		Agent.Info.ListenerName = ListenerName

		Teamserver.AgentAdd(Agent)
		Teamserver.AgentSendNotify(Agent)

		rawID := make([]byte, 4)
		binary.LittleEndian.PutUint32(rawID, uint32(Header.AgentID))

		if Teamserver.TenguEncryptInitResponse() && len(Agent.Encryption.ChaCha20Key) == 32 {
			enc, encErr := agent.TenguEncrypt(Agent.Encryption.ChaCha20Key, rawID)
			if encErr != nil {
				logger.Error("Tengu: encrypt init response: " + encErr.Error())
				return Response, false
			}
			_, err = Response.Write(enc)
		} else {
			_, err = Response.Write(rawID)
		}
		if err != nil {
			logger.Error("Tengu: couldn't write init response: " + err.Error())
			return Response, false
		}
		logger.Debug(fmt.Sprintf("Tengu agent registered: %s (%s@%s)", Agent.DisplayID, Agent.Info.Username, Agent.Info.Hostname))
	}

	return Response, true
}
