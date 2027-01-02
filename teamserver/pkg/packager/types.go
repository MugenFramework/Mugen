package packager

type (
	MiscType struct {
		Type       int
		MessageBox int
	}

	Head struct {
		Event int `json:"Event"`

		User    string `json:"User"`
		Time    string `json:"Time"`
		OneTime string `json:"OneTime"`
	}

	Body struct {
		SubEvent int            `json:"SubEvent"`
		Info     map[string]any `json:"Info"`
	}

	Packager struct{}

	Package struct {
		Head Head
		Body Body
	}

	Types struct {
		InitConnection struct {
			Type int

			OAuthRequest int
			Success      int
			Error        int
			InitInfo     int
			Profile      int
		}

		Listener struct {
			Type int

			Add    int
			Remove int
			Edit   int
			Mark   int
			Error  int
		}

		Chat struct {
			Type             int
			NewMessage       int
			NewListener      int
			NewSession       int
			NewUser          int
			UserDisconnected int
		}

		Credentials struct {
			Type int

			Add    int
			Edit   int
			Remove int
		}

		HostFile struct {
			Type int

			Add    int
			Remove int
		}

		Session struct {
			Type int

			NewSession    int
			Input         int
			Output        int
			Remove        int
			MarkAsDead    int
			UpdateSession int
			SetAlias      int
			SetMeta       int
			SetColor      int
			SetHidden     int
		}

		Gate struct {
			Type int

			Staged    int
			Stageless int
			MSOffice  int
		}

		// TODO: remove
		Module struct {
			Type int

			Register int
			Unload   int
			Call     int
		}

		Service struct {
			Type int

			RegisterAgent    int
			RegisterListener int
		}

		Misc struct {
			Type       int
			MessageBox int
		}

		Teamserver struct {
			Type    int
			Log     int
			Profile int
		}

		Resource struct {
			Type     int
			List     int
			Add      int
			Remove   int
			Download int
		}

		TaskHistory struct {
			Type       int
			List       int
			SetComment int
			Delete     int
			Sync       int
			Update     int
			ListAll    int
			Snapshot   int
		}

		OperatorTimeline struct {
			Type     int
			List     int
			Snapshot int
			Append   int
		}

		Loot struct {
			Type     int
			Add      int
			Download int
			Remove   int
		}
	}
)

var Type = Types{

	InitConnection: struct {
		Type         int
		OAuthRequest int
		Success      int
		Error        int
		InitInfo     int
		Profile      int
	}{
		Type: 0x1,

		Success:      0x1,
		Error:        0x2,
		OAuthRequest: 0x3,
		InitInfo:     0x4,
		Profile:      0x5,
	},

	Listener: struct {
		Type   int
		Add    int
		Remove int
		Edit   int
		Mark   int
		Error  int
	}{
		Type: 0x2,

		Add:    0x1,
		Edit:   0x2,
		Remove: 0x3,
		Mark:   0x4,
		Error:  0x5,
	},

	Chat: struct {
		Type             int
		NewMessage       int
		NewListener      int
		NewSession       int
		NewUser          int
		UserDisconnected int
	}{
		Type:             0x4,
		NewMessage:       0x1,
		NewListener:      0x2,
		NewSession:       0x3,
		NewUser:          0x4,
		UserDisconnected: 0x5,
	},

	Credentials: struct {
		Type   int
		Add    int
		Edit   int
		Remove int
	}{
		Type:   0x3,
		Add:    0x1,
		Edit:   0x2,
		Remove: 0x3,
	},

	HostFile: struct {
		Type   int
		Add    int
		Remove int
	}{
		Type:   0x6,
		Add:    0x1,
		Remove: 0x2,
	},

	Session: struct {
		Type          int
		NewSession    int
		Input         int
		Output        int
		Remove        int
		MarkAsDead    int
		UpdateSession int
		SetAlias      int
		SetMeta       int
		SetColor      int
		SetHidden     int
	}{
		Type:          0x7,
		NewSession:    0x1,
		Remove:        0x2,
		Input:         0x3,
		Output:        0x4,
		MarkAsDead:    0x5,
		UpdateSession: 0x6,
		SetAlias:      0x7,
		SetMeta:       0x8,
		SetColor:      0x9,
		SetHidden:     0xa,
	},

	Gate: struct {
		Type      int
		Staged    int
		Stageless int
		MSOffice  int
	}{
		Type:      0x5,
		Staged:    0x1,
		Stageless: 0x2,
		MSOffice:  0x3,
	},

	Module: struct {
		Type     int
		Register int
		Unload   int
		Call     int
	}{
		Type:     0x6,
		Register: 0x1,
		Unload:   0x2,
		Call:     0x3,
	},

	Misc: struct {
		Type       int
		MessageBox int
	}{
		Type:       0x7,
		MessageBox: 0x1,
	},

	Service: struct {
		Type             int
		RegisterAgent    int
		RegisterListener int
	}{
		Type:             0x9,
		RegisterAgent:    0x1,
		RegisterListener: 0x2,
	},

	Teamserver: struct {
		Type    int
		Log     int
		Profile int
	}{Type: 0x10, Log: 0x1, Profile: 0x2},

	Resource: struct {
		Type     int
		List     int
		Add      int
		Remove   int
		Download int
	}{Type: 0xA, List: 0x1, Add: 0x2, Remove: 0x3, Download: 0x4},

	TaskHistory: struct {
		Type       int
		List       int
		SetComment int
		Delete     int
		Sync       int
		Update     int
		ListAll    int
		Snapshot   int
	}{Type: 0xB, List: 0x1, SetComment: 0x2, Delete: 0x3, Sync: 0x4, Update: 0x5, ListAll: 0x6, Snapshot: 0x7},

	OperatorTimeline: struct {
		Type     int
		List     int
		Snapshot int
		Append   int
	}{Type: 0xD, List: 0x1, Snapshot: 0x2, Append: 0x3},

	Loot: struct {
		Type     int
		Add      int
		Download int
		Remove   int
	}{Type: 0xC, Add: 0x1, Download: 0x2, Remove: 0x3},
}
