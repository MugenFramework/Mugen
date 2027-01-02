package server

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"Mugen/pkg/agent"
	"Mugen/pkg/db"
	"Mugen/pkg/common/builder"
	"Mugen/pkg/common/resources"
	"Mugen/pkg/events"
	"Mugen/pkg/handlers"
	"Mugen/pkg/logger"
	"Mugen/pkg/logr"
	"Mugen/pkg/packager"
)

func (t *Teamserver) DispatchEvent(pk packager.Package) {
	switch pk.Head.Event {

	case packager.Type.Session.Type:

		switch pk.Body.SubEvent {

		case packager.Type.Session.MarkAsDead:
			if AgentID, ok := pk.Body.Info["AgentID"]; ok {
				for i := range t.Agents.Agents {
					if t.Agents.Agents[i].DisplayID == AgentID {

						if val, ok := pk.Body.Info["Marked"]; ok {
							if val == "Dead" {
								if aid, ok := AgentID.(string); ok {
									t.emitOperatorEvent(pk.Head.User, db.OpEventAgentDead, aid, "operator_mark_dead")
								}
								t.Died(t.Agents.Agents[i])
							} else if val == "Alive" {
								t.Agents.Agents[i].Active = true
							}
							t.AgentUpdate(t.Agents.Agents[i])
						}
					}
				}
			}

			break

		case packager.Type.Session.SetAlias:
			var AgentID string

			if val, ok := pk.Body.Info["AgentID"].(string); ok {
				AgentID = val
			} else {
				logger.Debug("SetAlias: no AgentID given")
				return
			}

			Alias, ok := pk.Body.Info["Alias"].(string)
			if !ok {
				logger.Debug("SetAlias: no Alias given")
				return
			}

			for i := range t.Agents.Agents {
				if t.Agents.Agents[i].DisplayID == AgentID {
					t.AgentSetAlias(t.Agents.Agents[i], Alias)
					break
				}
			}

			break

		case packager.Type.Session.SetMeta:
			var AgentID string

			if val, ok := pk.Body.Info["AgentID"].(string); ok {
				AgentID = val
			} else {
				logger.Debug("SetMeta: no AgentID given")
				return
			}

			Tags, _ := pk.Body.Info["Tags"].(string)
			Notes, _ := pk.Body.Info["Notes"].(string)

			for i := range t.Agents.Agents {
				if t.Agents.Agents[i].DisplayID == AgentID {
					t.AgentSetMeta(t.Agents.Agents[i], Tags, Notes)
					break
				}
			}

			break

		case packager.Type.Session.SetHidden:
			var AgentID string

			if val, ok := pk.Body.Info["AgentID"].(string); ok {
				AgentID = val
			} else {
				logger.Debug("SetHidden: no AgentID given")
				return
			}

			hiddenStr, _ := pk.Body.Info["Hidden"].(string)
			hidden := hiddenStr == "true" || hiddenStr == "1"

			for i := range t.Agents.Agents {
				if t.Agents.Agents[i].DisplayID == AgentID {
					t.AgentSetHidden(t.Agents.Agents[i], hidden)
					break
				}
			}

			break

		case packager.Type.Session.SetColor:
			var AgentID string

			if val, ok := pk.Body.Info["AgentID"].(string); ok {
				AgentID = val
			} else {
				logger.Debug("SetColor: no AgentID given")
				return
			}

			Color, _ := pk.Body.Info["Color"].(string)

			for i := range t.Agents.Agents {
				if t.Agents.Agents[i].DisplayID == AgentID {
					t.AgentSetColor(t.Agents.Agents[i], Color)
					break
				}
			}

			break

		case packager.Type.Session.Input:
			var (
				job       *agent.Job
				command   = 0
				AgentType = "Demon"
				err       error
				DemonID   string
				found     = false
			)

			if agentID, ok := pk.Body.Info["DemonID"].(string); ok {
				DemonID = agentID
			} else {
				logger.Debug("AgentID [" + agentID + "] not found")
				return
			}

			// track current task per agent for history persistence
			if taskID, ok := pk.Body.Info["TaskID"].(string); ok && taskID != "" {
				t.CurrentTaskID.Store(DemonID, taskID)
			}

			for i := range t.Agents.Agents {

				if t.Agents.Agents[i].DisplayID == DemonID {
					found = true

					// handle demon session input
					// TODO: maybe move to own function ?
					if t.Agents.Agents[i].Info.MagicValue == agent.DEMON_MAGIC_VALUE {

						var (
							Message  = new(map[string]string)
							taskID   string
							operator = pk.Head.User
							Console  = func(AgentID string, Message map[string]string) {
								if operator != "" {
									Message["Operator"] = operator
								}
								var (
									out, _ = json.Marshal(Message)
									outPk  = events.Demons.DemonOutput(DemonID, agent.MUGEN_CONSOLE_MESSAGE, string(out))
								)

								t.EventAppend(outPk)
								t.EventBroadcast("", outPk)
								t.noteTaskConsole(taskID, Message)
							}
						)

						if tid, ok := pk.Body.Info["TaskID"].(string); ok {
							taskID = tid
						}

						if val, ok := pk.Body.Info["CommandID"]; ok {

							if pk.Body.Info["CommandID"] == "Python Plugin" {

								// TODO: move to own function.
								logr.LogrInstance.AddAgentInput("Demon", pk.Body.Info["DemonID"].(string), pk.Head.User, pk.Body.Info["TaskID"].(string), pk.Body.Info["CommandLine"].(string), time.Now().UTC().Format("02/01/2006 15:04:05"))
								t.TaskRecord(pk.Body.Info["TaskID"].(string), DemonID, "Demon", pk.Head.User, pk.Body.Info["CommandLine"].(string))

								if pk.Head.OneTime == "true" {
									return
								}

								var backups = map[string]interface{}{
									"TaskID":      pk.Body.Info["TaskID"].(string),
									"DemonID":     DemonID,
									"CommandID":   "",
									"CommandLine": pk.Body.Info["CommandLine"].(string),
									"AgentType":   AgentType,
								}

								if _, ok := pk.Body.Info["CommandID"].(string); ok {
									backups["CommandID"] = pk.Body.Info["CommandID"]
								}

								if _, ok := pk.Body.Info["TaskMessage"].(string); ok {
									backups["TaskMessage"] = pk.Body.Info["TaskMessage"]
								}

								for k := range pk.Body.Info {
									delete(pk.Body.Info, k)
								}

								pk.Body.Info = backups

								t.EventAppend(pk)
								t.EventBroadcast(pk.Head.User, pk)

								return

							} else if pk.Body.Info["CommandID"] == "Teamserver" {

								// TODO: move to own function.
								logr.LogrInstance.AddAgentInput("Demon", pk.Body.Info["DemonID"].(string), pk.Head.User, pk.Body.Info["TaskID"].(string), pk.Body.Info["CommandLine"].(string), time.Now().UTC().Format("02/01/2006 15:04:05"))
								t.TaskRecord(pk.Body.Info["TaskID"].(string), DemonID, "Demon", pk.Head.User, pk.Body.Info["CommandLine"].(string))

								var Command = pk.Body.Info["Command"].(string)

								// résolution des ressources : "bof Rubeus.o ..." -> "bof /data/resources/Rubeus.o ..."
								Command = t.resolveResourceRef(Command)
								pk.Body.Info["Command"] = Command
								pk.Body.Info["CommandLine"] = Command

								if pk.Head.OneTime == "true" {
									return
								}

								var backups = map[string]interface{}{
									"TaskID":      pk.Body.Info["TaskID"].(string),
									"DemonID":     DemonID,
									"CommandID":   "",
									"CommandLine": pk.Body.Info["CommandLine"].(string),
									"AgentType":   AgentType,
								}

								if _, ok := pk.Body.Info["CommandID"].(string); ok {
									backups["CommandID"] = pk.Body.Info["CommandID"]
								}

								for k := range pk.Body.Info {
									delete(pk.Body.Info, k)
								}

								pk.Body.Info = backups

								t.EventAppend(pk)
								t.EventBroadcast(pk.Head.User, pk)

								if err = t.Agents.Agents[i].TeamserverTaskPrepare(Command, Console); err != nil {
									Console(t.Agents.Agents[i].NameID, map[string]string{
										"Type":    "Error",
										"Message": "Failed to create Task: " + err.Error(),
									})
									return
								}

								return

							} else {

								// TODO: move to own function.
								command, err = strconv.Atoi(val.(string))
								if err != nil {

									logger.Error("Failed to convert CommandID to integer: " + err.Error())
									command = 0

								} else {
									*Message = make(map[string]string)

									var ClientID string
									ClientID = ""
									t.Clients.Range(func(key, value any) bool {
										client := value.(*Client)
										if client.Username == pk.Head.User {
											ClientID = client.ClientID
											return false
										}
										return true
									})

									job, err = t.Agents.Agents[i].TaskPrepare(command, pk.Body.Info, Message, ClientID, t)
									if err != nil {
										Console(t.Agents.Agents[i].NameID, map[string]string{
											"Type":    "Error",
											"Message": "Failed to create Task: " + err.Error(),
										})
										return
									}

									if job != nil {
										t.Agents.Agents[i].AddJobToQueue(*job)
									}

									if t.Agents.Agents[i].Pivots.Parent != nil {
										logr.LogrInstance.AddAgentInput("Demon", t.Agents.Agents[i].NameID, pk.Head.User, pk.Body.Info["TaskID"].(string), pk.Body.Info["CommandLine"].(string), time.Now().UTC().Format("02/01/2006 15:04:05"))
										t.TaskRecord(pk.Body.Info["TaskID"].(string), t.Agents.Agents[i].NameID, "Demon", pk.Head.User, pk.Body.Info["CommandLine"].(string))
									} else {
										logr.LogrInstance.AddAgentInput("Demon", pk.Body.Info["DemonID"].(string), pk.Head.User, pk.Body.Info["TaskID"].(string), pk.Body.Info["CommandLine"].(string), time.Now().UTC().Format("02/01/2006 15:04:05"))
										t.TaskRecord(pk.Body.Info["TaskID"].(string), DemonID, "Demon", pk.Head.User, pk.Body.Info["CommandLine"].(string))
									}

									if pk.Head.OneTime == "true" {
										return
									}

									var backups = map[string]interface{}{
										"TaskID":      pk.Body.Info["TaskID"].(string),
										"DemonID":     DemonID,
										"CommandID":   "",
										"CommandLine": pk.Body.Info["CommandLine"].(string),
										"AgentType":   AgentType,
									}

									if _, ok := pk.Body.Info["CommandID"].(string); ok {
										backups["CommandID"] = pk.Body.Info["CommandID"]
									}

									for k := range pk.Body.Info {
										delete(pk.Body.Info, k)
									}

									pk.Body.Info = backups

									t.EventAppend(pk)
									t.EventBroadcast(pk.Head.User, pk)

									if Message != nil {
										Console(t.Agents.Agents[i].NameID, *Message)
									}

									return
								}
							}
						}

					} else if t.Agents.Agents[i].Info.MagicValue == agent.TENGU_MAGIC_VALUE {

						// Tengu agent: all commands go through the text-based task prepare.
						operator := pk.Head.User
						taskID := ""
						if tid, ok := pk.Body.Info["TaskID"].(string); ok {
							taskID = tid
						}
						var Console = func(AgentID string, Message map[string]string) {
							if operator != "" {
								Message["Operator"] = operator
							}
							out, _ := json.Marshal(Message)
							consolePk := events.Demons.DemonOutput(DemonID, agent.MUGEN_CONSOLE_MESSAGE, string(out))
							t.EventAppend(consolePk)
							t.EventBroadcast("", consolePk)
							t.noteTaskConsole(taskID, Message)
						}

						var Command string
						if cmd, ok := pk.Body.Info["Command"].(string); ok {
							Command = cmd
						} else if cmdline, ok := pk.Body.Info["CommandLine"].(string); ok {
							Command = cmdline
						}

						Command = t.resolveResourceRef(Command)

						logr.LogrInstance.AddAgentInput("Tengu", DemonID, pk.Head.User, taskID, Command, time.Now().UTC().Format("02/01/2006 15:04:05"))
						t.TaskRecord(taskID, DemonID, "Tengu", pk.Head.User, Command)

						var backups = map[string]interface{}{
							"TaskID":      taskID,
							"DemonID":     DemonID,
							"CommandID":   "",
							"CommandLine": Command,
							"AgentType":   "Tengu",
						}
						pk.Body.Info = backups
						t.EventAppend(pk)
						t.EventBroadcast(pk.Head.User, pk)

						if t.Agents.Agents[i].ResourceGet == nil {
							t.Agents.Agents[i].ResourceGet = func(name string) (string, bool) {
								return t.DB.ResourceGet(name)
							}
						}

						if err := t.Agents.Agents[i].TenguTeamserverTaskPrepare(Command, taskID, Console); err != nil {
							Console(t.Agents.Agents[i].NameID, map[string]string{
								"Type":    "Error",
								"Message": "Failed to queue task: " + err.Error(),
							})
						}
						return

					} else {

						for _, a := range t.Service.Agents {
							if a.MagicValue == fmt.Sprintf("0x%x", t.Agents.Agents[i].Info.MagicValue) {

								// Set agent type
								AgentType = a.Name

								if pk.Body.Info["CommandID"] == "Python Plugin" {
									logr.LogrInstance.AddAgentInput(AgentType, pk.Body.Info["DemonID"].(string), pk.Head.User, pk.Body.Info["TaskID"].(string), pk.Body.Info["CommandLine"].(string), time.Now().UTC().Format("02/01/2006 15:04:05"))
									t.TaskRecord(pk.Body.Info["TaskID"].(string), DemonID, AgentType, pk.Head.User, pk.Body.Info["CommandLine"].(string))

									if pk.Head.OneTime == "true" {
										return
									}

									var backups = map[string]interface{}{
										"TaskID":      pk.Body.Info["TaskID"].(string),
										"DemonID":     DemonID,
										"CommandID":   "",
										"CommandLine": pk.Body.Info["CommandLine"].(string),
										"AgentType":   AgentType,
									}

									if _, ok := pk.Body.Info["CommandID"].(string); ok {
										backups["CommandID"] = pk.Body.Info["CommandID"]
									}

									if _, ok := pk.Body.Info["TaskMessage"].(string); ok {
										backups["TaskMessage"] = pk.Body.Info["TaskMessage"]
									}

									for k := range pk.Body.Info {
										delete(pk.Body.Info, k)
									}

									pk.Body.Info = backups

									t.EventAppend(pk)
									t.EventBroadcast(pk.Head.User, pk)

									return

								} else {
									// Send command to agent service (no Agent.ToMap — breaks service JSON)
									a.SendTask(pk.Body.Info, map[string]any{
										"NameID": t.Agents.Agents[i].NameID,
									})

									// log agent input
									logr.LogrInstance.AddAgentInput(a.Name, pk.Body.Info["DemonID"].(string), pk.Head.User, pk.Body.Info["TaskID"].(string), pk.Body.Info["CommandLine"].(string), time.Now().UTC().Format("02/01/2006 15:04:05"))
									t.TaskRecord(pk.Body.Info["TaskID"].(string), DemonID, a.Name, pk.Head.User, pk.Body.Info["CommandLine"].(string))
								}

							}
						}
					}
					break
				}
			}

			if found == false {
				logger.Error(fmt.Sprintf("The AgentID %s was not found", DemonID))
				return
			}

			if pk.Head.OneTime == "true" {
				return
			}

			var backups = map[string]interface{}{
				"TaskID":      pk.Body.Info["TaskID"].(string),
				"DemonID":     DemonID,
				"CommandID":   "",
				"CommandLine": pk.Body.Info["CommandLine"].(string),
				"AgentType":   AgentType,
			}

			if _, ok := pk.Body.Info["CommandID"].(string); ok {
				backups["CommandID"] = pk.Body.Info["CommandID"]
			}

			for k := range pk.Body.Info {
				delete(pk.Body.Info, k)
			}

			pk.Body.Info = backups

			t.EventAppend(pk)
			t.EventBroadcast(pk.Head.User, pk)
		}

	case packager.Type.Chat.Type:

		switch pk.Body.SubEvent {

		case packager.Type.Chat.NewMessage:
			t.EventBroadcast("", pk)
			break

		case packager.Type.Chat.NewSession:
			t.EventBroadcast("", pk)
			break

		case packager.Type.Chat.NewListener:
			t.EventBroadcast("", pk)
			break

		}

	case packager.Type.Listener.Type:
		switch pk.Body.SubEvent {

		case packager.Type.Listener.Add:

			var Protocol = pk.Body.Info["Protocol"].(string)

			switch Protocol {

			case handlers.AGENT_HTTP, handlers.AGENT_HTTPS:

				var (
					HostBind string
					Hosts    []string
					Headers  []string
					Uris     []string
				)

				HostBind = pk.Body.Info["HostBind"].(string)

				for _, s := range strings.Split(pk.Body.Info["Hosts"].(string), ", ") {
					if len(s) > 0 {
						Hosts = append(Hosts, s)
					}
				}

				for _, s := range strings.Split(pk.Body.Info["Headers"].(string), ", ") {
					if len(s) > 0 {
						Headers = append(Headers, s)
					}
				}

				for _, s := range strings.Split(pk.Body.Info["Uris"].(string), ", ") {
					if len(s) > 0 {
						Uris = append(Uris, s)
					}
				}

				var Config = handlers.HTTPConfig{
					Name:         pk.Body.Info["Name"].(string),
					Hosts:        Hosts,
					HostBind:     HostBind,
					HostRotation: pk.Body.Info["HostRotation"].(string),
					PortBind:     pk.Body.Info["PortBind"].(string),
					PortConn:     pk.Body.Info["PortConn"].(string),
					Headers:      Headers,
					Uris:         Uris,
					HostHeader:   pk.Body.Info["HostHeader"].(string),
					UserAgent:    pk.Body.Info["UserAgent"].(string),
					BehindRedir:  t.Profile.Config.Demon.TrustXForwardedFor,
				}

				if val, ok := pk.Body.Info["Proxy Enabled"].(string); ok {
					Config.Proxy.Enabled = false

					if val == "true" {
						Config.Proxy.Enabled = true

						if val, ok = pk.Body.Info["Proxy Type"].(string); ok {
							Config.Proxy.Type = val
						} else {
							t.Clients.Range(func(key, value any) bool {
								id := key.(string)
								client := value.(*Client)
								if client.Username == pk.Head.User {
									err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), errors.New("proxy type not specified")))
									if err != nil {
										logger.Error("Failed to send Event: " + err.Error())
									}
									return false
								}
								return true
							})
						}

						if val, ok = pk.Body.Info["Proxy Host"].(string); ok {
							Config.Proxy.Host = val
						} else {
							t.Clients.Range(func(key, value any) bool {
								id := key.(string)
								client := value.(*Client)
								if client.Username == pk.Head.User {
									err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), errors.New("proxy host not specified")))
									if err != nil {
										logger.Error("Failed to send Event: " + err.Error())
									}
									return false
								}
								return true
							})
						}

						if val, ok = pk.Body.Info["Proxy Port"].(string); ok {
							Config.Proxy.Port = val
						} else {
							t.Clients.Range(func(key, value any) bool {
								id := key.(string)
								client := value.(*Client)
								if client.Username == pk.Head.User {
									err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), errors.New("proxy port not specified")))
									if err != nil {
										logger.Error("Failed to send Event: " + err.Error())
									}
									return false
								}
								return true
							})
							return
						}

						if val, ok = pk.Body.Info["Proxy Username"].(string); ok {
							Config.Proxy.Username = val
						} else {
							t.Clients.Range(func(key, value any) bool {
								id := key.(string)
								client := value.(*Client)
								if client.Username == pk.Head.User {
									err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), errors.New("proxy username not specified")))
									if err != nil {
										logger.Error("Failed to send Event: " + err.Error())
									}
									return false
								}
								return true
							})
							return
						}

						if val, ok = pk.Body.Info["Proxy Password"].(string); ok {
							Config.Proxy.Password = val
						} else {
							t.Clients.Range(func(key, value any) bool {
								id := key.(string)
								client := value.(*Client)
								if client.Username == pk.Head.User {
									err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), errors.New("proxy password not specified")))
									if err != nil {
										logger.Error("Failed to send Event: " + err.Error())
									}
									return false
								}
								return true
							})
							return
						}
					}
				}

				if pk.Body.Info["Secure"].(string) == "true" {
					Config.Secure = true
				}

				if err := t.ListenerStart(handlers.LISTENER_HTTP, Config); err != nil {
					t.Clients.Range(func(key, value any) bool {
						id := key.(string)
						client := value.(*Client)
						if client.Username == pk.Head.User {
							err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), err))
							if err != nil {
								logger.Error("Failed to send Event: " + err.Error())
							}
							return false
						}
						return true
					})
				}

				break

			case handlers.AGENT_PIVOT_SMB:
				var (
					SmdConfig handlers.SMBConfig
					found     bool
				)

				SmdConfig.Name, found = pk.Body.Info["Name"].(string)
				if !found {
					SmdConfig.Name = ""
				}

				SmdConfig.PipeName, found = pk.Body.Info["PipeName"].(string)
				if !found {
					SmdConfig.Name = ""
				}

				if err := t.ListenerStart(handlers.LISTENER_PIVOT_SMB, SmdConfig); err != nil {
					t.Clients.Range(func(key, value any) bool {
						id := key.(string)
						client := value.(*Client)
						if client.Username == pk.Head.User {
							err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), err))
							if err != nil {
								logger.Error("Failed to send Event: " + err.Error())
							}
							return false
						}
						return true
					})
				}

				break

			case handlers.AGENT_EXTERNAL:
				var (
					ExtConfig handlers.ExternalConfig
					found     bool
				)

				ExtConfig.Name, found = pk.Body.Info["Name"].(string)
				if !found {
					ExtConfig.Name = ""
				}

				ExtConfig.Endpoint, found = pk.Body.Info["Endpoint"].(string)
				if !found {
					logger.Error("Listener SMB Pivot: Endpoint not specified")
					return
				}

				if err := t.ListenerStart(handlers.LISTENER_EXTERNAL, ExtConfig); err != nil {
					t.Clients.Range(func(key, value any) bool {
						id := key.(string)
						client := value.(*Client)
						if client.Username == pk.Head.User {
							err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), err))
							if err != nil {
								logger.Error("Failed to send Event: " + err.Error())
							}
							return false
						}
						return true
					})
				}

				break

			case handlers.AGENT_DNS:
				bindPort, _ := strconv.Atoi(fmt.Sprintf("%v", pk.Body.Info["BindPort"]))
				dnsConfig := handlers.DNSConfig{
					Name:     fmt.Sprintf("%v", pk.Body.Info["Name"]),
					BindHost: fmt.Sprintf("%v", pk.Body.Info["BindHost"]),
					BindPort: bindPort,
					Domain:   fmt.Sprintf("%v", pk.Body.Info["Domain"]),
				}
				if err := t.ListenerStart(handlers.LISTENER_DNS, dnsConfig); err != nil {
					t.Clients.Range(func(key, value any) bool {
						id := key.(string)
						client := value.(*Client)
						if client.Username == pk.Head.User {
							_ = t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, dnsConfig.Name, err))
							return false
						}
						return true
					})
				}
				break

			case handlers.AGENT_DOH:
				dohConfig := handlers.DoHConfig{
					Name:     fmt.Sprintf("%v", pk.Body.Info["Name"]),
					BindHost: fmt.Sprintf("%v", pk.Body.Info["BindHost"]),
					PortBind: fmt.Sprintf("%v", pk.Body.Info["PortBind"]),
					Domain:   fmt.Sprintf("%v", pk.Body.Info["Domain"]),
				}
				if fmt.Sprintf("%v", pk.Body.Info["Secure"]) == "true" {
					dohConfig.Secure = true
				}
				if err := t.ListenerStart(handlers.LISTENER_DOH, dohConfig); err != nil {
					t.Clients.Range(func(key, value any) bool {
						id := key.(string)
						client := value.(*Client)
						if client.Username == pk.Head.User {
							_ = t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, dohConfig.Name, err))
							return false
						}
						return true
					})
				}
				break

			case handlers.AGENT_PIVOT_TCP:
				pivotPort, _ := strconv.Atoi(fmt.Sprintf("%v", pk.Body.Info["PivotPort"]))
				tcpConfig := handlers.TCPConfig{
					Name:      fmt.Sprintf("%v", pk.Body.Info["Name"]),
					PivotHost: fmt.Sprintf("%v", pk.Body.Info["PivotHost"]),
					PivotPort: pivotPort,
				}
				if err := t.ListenerStart(handlers.LISTENER_PIVOT_TCP, tcpConfig); err != nil {
					t.Clients.Range(func(key, value any) bool {
						id := key.(string)
						client := value.(*Client)
						if client.Username == pk.Head.User {
							_ = t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, tcpConfig.Name, err))
							return false
						}
						return true
					})
				}
				break

			default:

				// check if the service endpoint is up and available
				if t.Service != nil {

					for _, listener := range t.Service.Listeners {

						if Protocol == listener.Name {

							var (
								ListenerName string
								err          error
							)

							// retrieve the listener name
							if val, ok := pk.Body.Info["Name"]; ok {
								ListenerName = val.(string)
							}

							// try to start the listener.
							if err = listener.Start(pk.Body.Info); err != nil {
								t.EventListenerError(ListenerName, err)
							}

							// append the listener to the teamserver listener array
							t.Listeners = append(t.Listeners, &Listener{
								Name: ListenerName,
								Type: handlers.LISTENER_SERVICE,
								Config: handlers.Service{
									Service: listener,
									Info:    pk.Body.Info,
								},
							})

							// break from this switch
							return
						}

					}

				}

				// didn't found the protocol type so just abort
				logger.Error("Listener Type not found: ", Protocol)

				break
			}

			break

		case packager.Type.Listener.Remove:

			if val, ok := pk.Body.Info["Name"]; ok {
				t.ListenerRemove(val.(string))

				var p = events.Listener.ListenerRemove(val.(string))

				t.EventAppend(p)
				t.EventBroadcast("", p)
			}

			break

		case packager.Type.Listener.Edit:

			var Protocol = pk.Body.Info["Protocol"].(string)
			switch Protocol {

			case handlers.AGENT_HTTP, handlers.AGENT_HTTPS:
				var (
					HostBind string
					Hosts    []string
					Headers  []string
					Uris     []string
				)

				HostBind = pk.Body.Info["HostBind"].(string)

				for _, s := range strings.Split(pk.Body.Info["Hosts"].(string), ", ") {
					if len(s) > 0 {
						Hosts = append(Hosts, s)
					}
				}

				for _, s := range strings.Split(pk.Body.Info["Headers"].(string), ", ") {
					if len(s) > 0 {
						Headers = append(Headers, s)
					}
				}

				for _, s := range strings.Split(pk.Body.Info["Uris"].(string), ", ") {
					if len(s) > 0 {
						Uris = append(Uris, s)
					}
				}

				var Config = handlers.HTTPConfig{
					Name:         pk.Body.Info["Name"].(string),
					Hosts:        Hosts,
					HostBind:     HostBind,
					HostRotation: pk.Body.Info["HostRotation"].(string),
					PortBind:     pk.Body.Info["PortBind"].(string),
					PortConn:     pk.Body.Info["PortConn"].(string),
					Headers:      Headers,
					Uris:         Uris,
					HostHeader:   pk.Body.Info["HostHeader"].(string),
					UserAgent:    pk.Body.Info["UserAgent"].(string),
				}

				if val, ok := pk.Body.Info["Proxy Enabled"].(string); ok {
					Config.Proxy.Enabled = false

					if val == "true" {
						Config.Proxy.Enabled = true

						if val, ok = pk.Body.Info["Proxy Type"].(string); ok {
							Config.Proxy.Type = val
						} else {
							t.Clients.Range(func(key, value any) bool {
								id := key.(string)
								client := value.(*Client)
								if client.Username == pk.Head.User {
									err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), errors.New("proxy type not specified")))
									if err != nil {
										logger.Error("Failed to send Event: " + err.Error())
									}
									return false
								}
								return true
							})
						}

						if val, ok = pk.Body.Info["Proxy Host"].(string); ok {
							Config.Proxy.Host = val
						} else {
							t.Clients.Range(func(key, value any) bool {
								id := key.(string)
								client := value.(*Client)
								if client.Username == pk.Head.User {
									err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), errors.New("proxy host not specified")))
									if err != nil {
										logger.Error("Failed to send Event: " + err.Error())
									}
									return false
								}
								return true
							})
						}

						if val, ok = pk.Body.Info["Proxy Port"].(string); ok {
							Config.Proxy.Port = val
						} else {
							t.Clients.Range(func(key, value any) bool {
								id := key.(string)
								client := value.(*Client)
								if client.Username == pk.Head.User {
									err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), errors.New("proxy port not specified")))
									if err != nil {
										logger.Error("Failed to send Event: " + err.Error())
									}
									return false
								}
								return true
							})
							return
						}

						if val, ok = pk.Body.Info["Proxy Username"].(string); ok {
							Config.Proxy.Username = val
						} else {
							t.Clients.Range(func(key, value any) bool {
								id := key.(string)
								client := value.(*Client)
								if client.Username == pk.Head.User {
									err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), errors.New("proxy username not specified")))
									if err != nil {
										logger.Error("Failed to send Event: " + err.Error())
									}
									return false
								}
								return true
							})
							return
						}

						if val, ok = pk.Body.Info["Proxy Password"].(string); ok {
							Config.Proxy.Password = val
						} else {
							t.Clients.Range(func(key, value any) bool {
								id := key.(string)
								client := value.(*Client)
								if client.Username == pk.Head.User {
									err := t.SendEvent(id, events.Listener.ListenerError(pk.Head.User, pk.Body.Info["Name"].(string), errors.New("proxy password not specified")))
									if err != nil {
										logger.Error("Failed to send Event: " + err.Error())
									}
									return false
								}
								return true
							})
							return
						}
					}
				}

				if pk.Body.Info["Secure"].(string) == "true" {
					Config.Secure = true
				}

				t.ListenerEdit(handlers.LISTENER_HTTP, Config)

				var p = events.Listener.ListenerEdit(handlers.LISTENER_HTTP, &Config)

				t.EventAppend(p)
				t.EventBroadcast("", p)

				break

			}

			break
		}

	case packager.Type.Gate.Type:

		switch pk.Body.SubEvent {
		case packager.Type.Gate.Stageless:
			var (
				AgentType      = pk.Body.Info["AgentType"].(string)
				ListenerName   = pk.Body.Info["Listener"].(string)
				Arch           = pk.Body.Info["Arch"].(string)
				Format         = pk.Body.Info["Format"].(string)
				Config         = pk.Body.Info["Config"].(string)
				SendConsoleMsg func(MsgType, Message string)
				ClientID       string
			)

			t.Clients.Range(func(key, value any) bool {
				Client := value.(*Client)
				if Client.Username == pk.Head.User {
					ClientID = Client.ClientID
					return false
				}
				return true
			})

			SendConsoleMsg = func(MsgType, Message string) {
				err := t.SendEvent(ClientID, events.Gate.SendConsoleMessage(MsgType, Message))
				if err != nil {
					logger.Error("Couldn't send Event: " + err.Error())
					return
				}
			}

			if AgentType == "Demon" {
				go func() {
					var ConfigMap = make(map[string]any)

					err := json.Unmarshal([]byte(Config), &ConfigMap)
					if err != nil {
						logger.Error("Failed to Unmarshal json to object: " + err.Error())
						return
					}

					var PayloadBuilder = builder.NewBuilder(builder.BuilderConfig{
						Compiler64: t.Settings.Compiler64,
						Compiler86: t.Settings.Compiler32,
						Nasm:       t.Settings.Nasm,
						DebugDev:   t.Flags.Server.DebugDev,
						SendLogs:   t.Flags.Server.SendLogs,
					})

					PayloadBuilder.ClientId = ClientID

					if PayloadBuilder.ClientId == "" {
						logger.Error("Couldn't find the Client")
						return
					}

					PayloadBuilder.SendConsoleMessage = SendConsoleMsg

					err = PayloadBuilder.SetConfig(Config)
					if err != nil {
						return
					}

					if Arch == "x64" {
						PayloadBuilder.SetArch(builder.ARCHITECTURE_X64)
					} else {
						PayloadBuilder.SetArch(builder.ARCHITECTURE_X86)
					}

					var Ext string
					if Arch == "x64" {
						Ext = ".x64"
					} else {
						Ext = ".x86"
					}
					logger.Debug(Format)
					if Format == "Windows Exe" {
						PayloadBuilder.SetFormat(builder.FILETYPE_WINDOWS_EXE)
						Ext += ".exe"
					} else if Format == "Windows Service Exe" {
						PayloadBuilder.SetFormat(builder.FILETYPE_WINDOWS_SERVICE_EXE)
						Ext += ".exe"
					} else if Format == "Windows Dll" {
						PayloadBuilder.SetFormat(builder.FILETYPE_WINDOWS_DLL)
						Ext += ".dll"
					} else if Format == "Windows Reflective Dll" {
						PayloadBuilder.SetFormat(builder.FILETYPE_WINDOWS_REFLECTIVE_DLL)
						Ext += ".dll"
					} else if Format == "Windows Shellcode" {
						PayloadBuilder.SetFormat(builder.FILETYPE_WINDOWS_RAW_BINARY)
						Ext += ".bin"
					} else {
						logger.Error("Unknown Format: " + Format)
						return
					}

					for i := 0; i < len(t.Listeners); i++ {
						if t.Listeners[i].Name == ListenerName {
							PayloadBuilder.SetListener(t.Listeners[i].Type, t.Listeners[i].Config)
						}
					}

					PayloadBuilder.SetExtension(Ext)

					if t.Profile.Config.Demon != nil && t.Profile.Config.Demon.Binary != nil {
						PayloadBuilder.SetPatchConfig(t.Profile.Config.Demon.Binary)
					}

					if PayloadBuilder.Build() {
						pal := PayloadBuilder.GetPayloadBytes()
						if len(pal) > 0 {
							err := t.SendEvent(PayloadBuilder.ClientId, events.Gate.SendStageless("demon"+Ext, pal))
							if err != nil {
								logger.Error("Error while sending event: " + err.Error())
								return
							}
							PayloadBuilder.DeletePayload()
						}
					}
				}()
			} else if AgentType == "Tengu" {
				go func() {
					var ConfigMap = make(map[string]any)
					err := json.Unmarshal([]byte(Config), &ConfigMap)
					if err != nil {
						logger.Error("Tengu: Failed to unmarshal config: " + err.Error())
						return
					}

					if Format == "Linux Stager" {
						stager := builder.NewTenguStagerBuilder()
						stager.ClientId = ClientID
						stager.SendConsoleMessage = SendConsoleMsg
						stager.SetConfig(ConfigMap)
						stager.SetExtension(".elf")
						for i := 0; i < len(t.Listeners); i++ {
							if t.Listeners[i].Name == ListenerName {
								stager.SetListener(t.Listeners[i].Type, t.Listeners[i].Config)
							}
						}
						if stager.Build() {
							pal := stager.GetPayloadBytes()
							if len(pal) > 0 {
								err := t.SendEvent(ClientID, events.Gate.SendStageless("tengu-stager.elf", pal))
								if err != nil {
									logger.Error("Tengu stager: error sending payload: " + err.Error())
									return
								}
							}
							stager.DeletePayload()
						}
					} else {
						tenguBuilder := builder.NewTenguBuilder()
						tenguBuilder.ClientId = ClientID
						tenguBuilder.SendConsoleMessage = SendConsoleMsg
						tenguBuilder.SetConfig(ConfigMap)
						tenguBuilder.SetExtension(".elf")

						for i := 0; i < len(t.Listeners); i++ {
							if t.Listeners[i].Name == ListenerName {
								tenguBuilder.SetListener(t.Listeners[i].Type, t.Listeners[i].Config)
							}
						}

						if tenguBuilder.Build() {
							pal := tenguBuilder.GetPayloadBytes()
							if len(pal) > 0 {
								err := t.SendEvent(ClientID, events.Gate.SendStageless("tengu.elf", pal))
								if err != nil {
									logger.Error("Tengu: error sending payload event: " + err.Error())
									return
								}
								tenguBuilder.DeletePayload()
							}
						}
					}
				}()
			} else {
				// send to Services
				for _, Agent := range t.Service.Agents {
					if Agent.Name == AgentType {
						var ConfigMap = make(map[string]any)

						err := json.Unmarshal([]byte(Config), &ConfigMap)
						if err != nil {
							logger.Error("Failed to Unmarshal json to object: " + err.Error())
							SendConsoleMsg("Error", "Failed to Unmarshal json to object: "+err.Error())
							return
						}

						var Options = map[string]any{
							"Listener": t.ListenerGetInfo(ListenerName),
							"Arch":     Arch,
							"Format":   Format,
						}

						Agent.SendAgentBuildRequest(ClientID, ConfigMap, Options)
					}
				}

			}
		}

	case packager.Type.Resource.Type:

		switch pk.Body.SubEvent {

		case packager.Type.Resource.Add:
			name, nameOk := pk.Body.Info["Name"].(string)
			content, contentOk := pk.Body.Info["Content"].(string)
			kind, _ := pk.Body.Info["Kind"].(string)
			if !nameOk || !contentOk || name == "" {
				return
			}
			safeName, ok := resources.SafeFileName(name)
			if !ok {
				logger.Error("Resource.Add: invalid resource name")
				return
			}
			name = safeName
			if kind == "" {
				kind = "other"
			}

			data, err := base64.StdEncoding.DecodeString(content)
			if err != nil {
				logger.Error("Resource.Add: base64 decode error: " + err.Error())
				return
			}

			resDir := filepath.Join(t.ResourcesDir, "resources")
			if err := os.MkdirAll(resDir, 0o755); err != nil {
				logger.Error("Resource.Add: mkdir error: " + err.Error())
				return
			}

			path := filepath.Join(resDir, name)
			if err := os.WriteFile(path, data, 0o644); err != nil {
				logger.Error("Resource.Add: write error: " + err.Error())
				return
			}

			sum := sha256.Sum256(data)
			hash := hex.EncodeToString(sum[:])
			user, _ := pk.Body.Info["User"].(string)
			addedAt := time.Now().Format("02/01/2006 15:04:05")
			if err := t.DB.ResourceAdd(name, path, kind, user, hash, int64(len(data)), addedAt); err != nil {
				logger.Error("Resource.Add: db error: " + err.Error())
				return
			}

			t.EventBroadcast("", events.Resources.List(t.DB.ResourceList()))

		case packager.Type.Resource.Remove:
			name, nameOk := pk.Body.Info["Name"].(string)
			if !nameOk || name == "" {
				return
			}

			if path, ok := t.DB.ResourceGet(name); ok {
				os.Remove(path)
			}

			if err := t.DB.ResourceRemove(name); err != nil {
				logger.Error("Resource.Remove: db error: " + err.Error())
				return
			}

			t.EventBroadcast("", events.Resources.List(t.DB.ResourceList()))

		case packager.Type.Resource.List:
			// broadcast la liste à tous les clients connectés
			t.EventBroadcast("", events.Resources.List(t.DB.ResourceList()))

		case packager.Type.Resource.Download:
			name, nameOk := pk.Body.Info["Name"].(string)
			requestUser, _ := pk.Body.Info["RequestUser"].(string)
			if !nameOk || name == "" {
				return
			}

			path, ok := t.DB.ResourceGet(name)
			if !ok {
				return
			}

			data, err := os.ReadFile(path)
			if err != nil {
				logger.Error("Resource.Download: read error: " + err.Error())
				return
			}

			t.EventBroadcast("", packager.Package{
				Head: packager.Head{Event: packager.Type.Resource.Type},
				Body: packager.Body{
					SubEvent: packager.Type.Resource.Download,
					Info: map[string]any{
						"Name":        name,
						"Content":     base64.StdEncoding.EncodeToString(data),
						"RequestUser": requestUser,
					},
				},
			})
		}

	case packager.Type.TaskHistory.Type:

		switch pk.Body.SubEvent {

		case packager.Type.TaskHistory.List:
			agentID, ok := pk.Body.Info["AgentID"].(string)
			if !ok || agentID == "" {
				return
			}
			tasks := t.enrichTasks(t.DB.TaskListByAgent(agentID))
			t.EventBroadcast("", events.TaskHistory.Sync(agentID, tasks))

		case packager.Type.TaskHistory.ListAll:
			tasks := t.enrichTasks(t.DB.TaskListAll(500))
			t.EventBroadcast("", events.TaskHistory.Snapshot(tasks))

		case packager.Type.TaskHistory.SetComment:
			taskID, ok1 := pk.Body.Info["TaskID"].(string)
			comment, ok2 := pk.Body.Info["Comment"].(string)
			if !ok1 || taskID == "" || !ok2 {
				return
			}
			t.DB.TaskSetComment(taskID, comment)

		case packager.Type.TaskHistory.Delete:
			taskID, ok := pk.Body.Info["TaskID"].(string)
			if !ok || taskID == "" {
				return
			}
			t.DB.TaskDelete(taskID)
		}

	case packager.Type.OperatorTimeline.Type:

		switch pk.Body.SubEvent {

		case packager.Type.OperatorTimeline.List:
			agentID, _ := pk.Body.Info["AgentID"].(string)
			limit := 500
			if raw, ok := pk.Body.Info["Limit"].(string); ok {
				if n, err := strconv.Atoi(raw); err == nil && n > 0 {
					limit = n
				}
			}
			if n, ok := pk.Body.Info["Limit"].(float64); ok && int(n) > 0 {
				limit = int(n)
			}
			timelineRows := t.DB.OperatorEventList(limit, agentID)
			t.EventBroadcast("", events.OperatorTimeline.Snapshot(timelineRows))
		}

	case packager.Type.Loot.Type:

		if logr.LogrInstance == nil {
			return
		}

		agentID, _ := pk.Body.Info["AgentID"].(string)
		kind, _ := pk.Body.Info["Kind"].(string)
		name, _ := pk.Body.Info["Name"].(string)
		if agentID == "" || name == "" {
			return
		}

		diskKind := ""
		switch kind {
		case "screenshot", logr.LootKindScreenshot:
			diskKind = logr.LootKindScreenshot
			kind = "screenshot"
		case "download", logr.LootKindDownload:
			diskKind = logr.LootKindDownload
			kind = "download"
		default:
			return
		}

		nameID := t.agentLootNameID(agentID)

		switch pk.Body.SubEvent {

		case packager.Type.Loot.Download:
			requestUser, _ := pk.Body.Info["RequestUser"].(string)
			data, err := logr.LogrInstance.ReadAgentFile(nameID, diskKind, name)
			if err != nil {
				logger.Error("Loot.Download: " + err.Error())
				return
			}
			t.EventBroadcast("", events.Loot.Download(
				agentID, kind, name,
				base64.StdEncoding.EncodeToString(data),
				requestUser,
			))

		case packager.Type.Loot.Remove:
			if err := logr.LogrInstance.RemoveAgentFile(nameID, diskKind, name); err != nil {
				logger.Error("Loot.Remove: " + err.Error())
				return
			}
			t.EventBroadcast("", events.Loot.Remove(agentID, kind, name))
		}
	}
}
