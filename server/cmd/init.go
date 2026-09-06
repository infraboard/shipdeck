package cmd

import (
	"context"
	"github.com/infraboard/shipdeck/server/mcenter/policy"
	"github.com/infraboard/shipdeck/server/mcenter/role"
	"github.com/infraboard/shipdeck/server/mcenter/user"
	"fmt"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/spf13/cobra"

	"github.com/infraboard/mcube/v2/ioc/server/cmd"
)

func init() {
	cmd.Root.AddCommand(initCmd)
}

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "初始化Admin用户名密码",
	Run: func(cmd *cobra.Command, args []string) {
		req := user.NewCreateUserRequest()
		req.IsAdmin = true
		req.EnabledApi = true

		cobra.CheckErr(survey.AskOne(
			&survey.Input{
				Message: "请输入管理员用户名称:",
				Default: "admin",
			},
			&req.UserName,
			survey.WithValidator(survey.Required),
		))
		cobra.CheckErr(survey.AskOne(
			&survey.Password{
				Message: "请输入管理员密码:",
			},
			&req.Password,
			survey.WithValidator(survey.Required),
		))

		var repeatPass string
		cobra.CheckErr(survey.AskOne(
			&survey.Password{
				Message: "再次输入管理员密码:",
			},
			&repeatPass,
			survey.WithValidator(survey.Required),
			survey.WithValidator(func(ans any) error {
				if ans.(string) != req.Password {
					return fmt.Errorf("两次输入的密码不一致")
				}
				return nil
			}),
		))

		// 添加管理员用户
		u, err := user.GetService().CreateUser(context.Background(), req)
		if err != nil && !strings.Contains(err.Error(), "Duplicate entry") {
			cobra.CheckErr(err)
		} else {
			fmt.Println("管理员用户已存在")
		}
		if u != nil {
			fmt.Println(u)
		}

		// 添加管理员角色
		for _, name := range []string{role.ROLE_ADMIN, role.ROLE_USER, role.ROLE_GUEST} {
			r, err := role.GetService().CreateRole(context.Background(), role.NewCreateRoleRequest().SetName(name).SetDescription(name+"角色").SetEnabled(true))
			if err != nil && !strings.Contains(err.Error(), "Duplicate entry") {
				cobra.CheckErr(err)
			}
			if r != nil {
				fmt.Println(r)
			}
		}

		// 为 admin 用户绑定 admin 角色
		adminUser, err := user.GetService().DescribeUser(context.Background(), user.NewDescribeUserRequestByUserName("admin"))
		if err == nil {
			roles, err := role.GetService().QueryRole(context.Background(), role.NewQueryRoleRequest())
			if err == nil {
				for _, r := range roles.Items {
					if r.Name != role.ROLE_ADMIN {
						continue
					}
					_, err := policy.GetService().CreatePolicy(context.Background(), policy.NewCreatePolicyRequest().
						SetUserId(adminUser.Id).
						SetRoleId(r.Id).
						SetEnabled(true))
					if err != nil && !strings.Contains(err.Error(), "already exists") {
						cobra.CheckErr(err)
					}
					break
				}
			}
		}
	},
}
