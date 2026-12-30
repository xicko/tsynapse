package explorer

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type ExplorerServer struct {
	Server           *string `json:"server,omitempty" enum:"smb,sftp,ftp,webdav" doc:"Needed for a new one"`
	Name             *string `json:"name,omitempty" maxLength:"100" doc:"How it is called in the list of places. Without one it is the host"`
	Host             *string `json:"host,omitempty" maxLength:"253" doc:"A name or an address that the computer can reach. Needed for a new one"`
	Port             *int    `json:"port,omitempty" minimum:"0" maximum:"65535" doc:"0 for the usual one"`
	Login            *string `json:"login,omitempty" maxLength:"256" doc:"Without one it is the account that tsynapse runs as for SFTP, and a guest for the others. For SMB it can have a domain in front, DOMAIN\\ada"`
	Password         *string `json:"password,omitempty" maxLength:"1024" writeOnly:"true" doc:"It stays on the computer and never comes back. Without one, SFTP uses the SSH keys of the account. It has to be typed again for another host, port, login, kind or trusted key"`
	Folder           *string `json:"folder,omitempty" maxLength:"4096" doc:"Where the place begins. Without one it is the folder where the server lets one in"`
	IsEncrypted      *bool   `json:"isEncrypted,omitempty" doc:"Only for FTP and WebDAV, and on for a new one. Without it others in the network can read the password and the files. SFTP always is, and for SMB the server decides"`
	TrustFingerprint string  `json:"trustFingerprint,omitempty" maxLength:"200" doc:"The fingerprint of a check that the owner compared, of the key of an SFTP server or of the certificate of the others. From then on only this one is taken"`
}

type ServerInput struct {
	Body struct {
		DeviceID string `json:"deviceId" minLength:"1" maxLength:"64" doc:"The computer that connects"`
		ExplorerServer
	}
}

type ServerCheckInput struct {
	Body struct {
		DeviceID string `json:"deviceId" minLength:"1" maxLength:"64" doc:"The computer that connects"`
		PlaceID  string `json:"placeId,omitempty" maxLength:"200" doc:"A server that the computer has. What is missing in the body is taken from it"`
		ExplorerServer
	}
}

type ServerOfHostInput struct {
	HostInput

	PlaceID string `path:"placeId" minLength:"1" maxLength:"200"`
}

type ServerChangeInput struct {
	ServerOfHostInput

	Body ExplorerServer
}

type ExplorerServerCheck struct {
	State       string `json:"state" enum:"ready,login,unknown_key,changed_key,unreachable" doc:"login: the server refuses the name or the password. unknown_key: nobody trusted its key yet. changed_key: it shows another one than before. No password was sent for either of these two"`
	Reason      string `json:"reason,omitempty" doc:"Why it is not ready" translate:"yes"`
	Fingerprint string `json:"fingerprint,omitempty" doc:"The key that the server shows, as ssh-keygen -l writes it, when the owner has to compare it"`
}

func (s *Service) registerServers(api huma.API) {
	huma.Register(api, core.WithSecrets(core.Operation("check-explorer-server", http.MethodPost, "/explorer/server-checks", tag, "Let a computer connect to a server once. Nothing is stored", http.StatusOK)), s.checkServer)
	huma.Register(api, core.WithSecrets(core.Operation("add-explorer-server", http.MethodPost, "/explorer/servers", tag, "Add a server to the places of a computer, after it connected to it", http.StatusCreated)), s.addServer)
	huma.Register(api, core.WithSecrets(core.Operation("change-explorer-server", http.MethodPatch, "/explorer/servers/{placeId}", tag, "Change a server of a computer, after it connected with what is new", http.StatusOK)), s.changeServer)
	huma.Register(api, core.Operation("remove-explorer-server", http.MethodDelete, "/explorer/servers/{placeId}", tag, "Remove a server from the places of a computer, with its password", http.StatusNoContent), s.removeServer)
}

func (one ExplorerServer) forNode(placeID string) nodelink.ExplorerServer {
	return nodelink.ExplorerServer{
		PlaceID: placeID, Server: one.Server, Name: one.Name, Host: one.Host, Port: one.Port, Login: one.Login, Password: one.Password,
		Folder: one.Folder, IsEncrypted: one.IsEncrypted, TrustFingerprint: one.TrustFingerprint,
	}
}

func (s *Service) checkServer(ctx context.Context, input *ServerCheckInput) (*core.Output[ExplorerServerCheck], error) {
	server := input.Body.forNode(input.Body.PlaceID)
	if !isOwn(ctx, input.Body.DeviceID) {
		if err := s.needPhoneForServer(ctx, input.Body.DeviceID, server); err != nil {
			return nil, err
		}
	}
	var answer nodelink.ExplorerServerCheck
	if err := s.ask(ctx, input.Body.DeviceID, nodelink.MethodExplorerCheckServer, server, &answer); err != nil {
		return nil, err
	}
	return &core.Output[ExplorerServerCheck]{Body: ExplorerServerCheck(answer)}, nil
}

func (s *Service) addServer(ctx context.Context, input *ServerInput) (*core.Output[ExplorerPlace], error) {
	return s.keepServer(ctx, input.Body.DeviceID, input.Body.forNode(""))
}

func (s *Service) changeServer(ctx context.Context, input *ServerChangeInput) (*core.Output[ExplorerPlace], error) {
	return s.keepServer(ctx, input.DeviceID, input.Body.forNode(input.PlaceID))
}

func (s *Service) keepServer(ctx context.Context, deviceID string, server nodelink.ExplorerServer) (*core.Output[ExplorerPlace], error) {
	if err := s.needPhoneForServer(ctx, deviceID, server); err != nil {
		return nil, err
	}
	var kept nodelink.ExplorerPlace
	if err := s.change(ctx, deviceID, nodelink.MethodExplorerKeepServer, nodelink.MethodExplorerKeepServer, server, &kept); err != nil {
		return nil, err
	}
	return &core.Output[ExplorerPlace]{Body: placeOf(kept)}, nil
}

func (s *Service) removeServer(ctx context.Context, input *ServerOfHostInput) (*core.Empty, error) {
	return nil, s.change(ctx, input.DeviceID, nodelink.MethodExplorerForgetServer, nodelink.MethodExplorerForgetServer, nodelink.ExplorerPlaceID{PlaceID: input.PlaceID}, nil)
}
