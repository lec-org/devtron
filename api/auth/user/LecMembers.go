package user

import (
	"github.com/devtron-labs/devtron/api/restHandler/common"
	"github.com/devtron-labs/devtron/pkg/auth/authorisation/casbin"
	"github.com/devtron-labs/devtron/pkg/auth/user/bean"
	"github.com/devtron-labs/devtron/pkg/lec"
	"net/http"
)

// LecMembers 位于成员权限管理页；只有平台管理员可以查询可授权的正式成员。
func (handler UserRestHandlerImpl) LecMembers(w http.ResponseWriter, r *http.Request) {
	userID, err := handler.userService.GetLoggedInUser(r)
	if err != nil || userID == 0 {
		common.HandleUnauthorized(w, r)
		return
	}
	if !handler.enforcer.Enforce(r.Header.Get("token"), casbin.ResourceGlobal, casbin.ActionGet, "*") {
		common.WriteJsonResp(w, lec.ErrIdentity, nil, http.StatusForbidden)
		return
	}
	resolver, err := lec.DefaultIdentity()
	if err != nil {
		common.WriteJsonResp(w, err, nil, http.StatusServiceUnavailable)
		return
	}
	response := struct {
		Enabled bool           `json:"enabled"`
		Members []lec.Identity `json:"members"`
	}{Members: make([]lec.Identity, 0)}
	if resolver != nil {
		response.Enabled = true
		response.Members, err = resolver.ListMembers(r.Context())
		if err != nil {
			common.WriteJsonResp(w, err, nil, http.StatusServiceUnavailable)
			return
		}
	}
	common.WriteJsonResp(w, nil, response, http.StatusOK)
}

// fillMemberNames 只修饰展示字段（姓名、头像、LecSSO 组织角色），查询失败不改变账号键和既有权限。
func (handler UserRestHandlerImpl) fillMemberNames(r *http.Request, users []bean.UserInfo) {
	resolver, err := lec.DefaultIdentity()
	if err != nil || resolver == nil {
		return
	}
	members, err := resolver.ListMembers(r.Context())
	if err != nil {
		return
	}
	type memberDisplay struct {
		label  string
		avatar string
		roles  []string
	}
	displays := make(map[string]memberDisplay, len(members))
	for _, member := range members {
		label := member.Name
		if label == "" {
			label = member.Username
		}
		if label == "" {
			label = "未命名成员"
		}
		displays[member.Account] = memberDisplay{
			label:  label,
			avatar: member.Avatar,
			roles:  member.OrganizationRoles,
		}
	}
	for i := range users {
		info, ok := displays[users[i].EmailId]
		if !ok {
			continue
		}
		users[i].DisplayName = info.label
		users[i].AvatarUrl = info.avatar
		users[i].SsoRoles = info.roles
	}
}

// fillSingleMemberProfile 供用户详情接口补齐单个成员的展示资料，查询失败不影响原有权限编辑。
func (handler UserRestHandlerImpl) fillSingleMemberProfile(r *http.Request, userInfo *bean.UserInfo) {
	if userInfo == nil {
		return
	}
	resolver, err := lec.DefaultIdentity()
	if err != nil || resolver == nil {
		return
	}
	member, ok, err := resolver.MemberByAccount(r.Context(), userInfo.EmailId)
	if err != nil || !ok {
		return
	}
	userInfo.DisplayName = member.DisplayLabel()
	userInfo.AvatarUrl = member.Avatar
	userInfo.SsoRoles = member.OrganizationRoles
}
