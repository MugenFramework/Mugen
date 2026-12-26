package agent

// SocksCloseAll stops every local SOCKS listener for this agent and drops client state.
// When queueAgentJobs is true, Demon socket-close jobs are queued so the implant releases remote sockets.
func (a *Agent) SocksCloseAll(queueAgentJobs bool) {
	a.SocksSvrMtx.Lock()
	defer a.SocksSvrMtx.Unlock()

	for i := len(a.SocksSvr) - 1; i >= 0; i-- {
		a.closeSocksServerLocked(i, queueAgentJobs)
	}
}

func (a *Agent) closeSocksServerLocked(i int, queueAgentJobs bool) {
	srv := a.SocksSvr[i].Server
	if srv != nil {
		socketIDs := append([]int32(nil), srv.Clients...)
		srv.Close()
		for _, socketID := range socketIDs {
			a.SocksClientClose(socketID)
			if queueAgentJobs {
				a.AddJobToQueue(Job{
					Command: COMMAND_SOCKET,
					Data: []any{
						SOCKET_COMMAND_CLOSE,
						socketID,
					},
				})
			}
		}
	}
	a.SocksSvr = append(a.SocksSvr[:i], a.SocksSvr[i+1:]...)
}

// SocksKillByAddr stops one SOCKS listener by bind port (Addr field, e.g. "1080").
func (a *Agent) SocksKillByAddr(addr string, queueAgentJobs bool) bool {
	a.SocksSvrMtx.Lock()
	defer a.SocksSvrMtx.Unlock()

	for i := range a.SocksSvr {
		if a.SocksSvr[i].Addr == addr {
			a.closeSocksServerLocked(i, queueAgentJobs)
			return true
		}
	}
	return false
}