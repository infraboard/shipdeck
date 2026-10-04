package impl

import (
	"testing"

	apprelease "github.com/infraboard/shipdeck/server/mdeploy/apprelease"
	servicedeploy "github.com/infraboard/shipdeck/server/mdeploy/service_deploy"
)

func TestMemberStatusFromRollbackDeploy(t *testing.T) {
	cases := []struct {
		name   string
		dep    *servicedeploy.ServiceDeploy
		want   apprelease.MEMBER_REMEDIATION_STATUS
		wantOK bool
	}{
		{
			name:   "nil",
			dep:    nil,
			wantOK: false,
		},
		{
			name: "rollback_success",
			dep: &servicedeploy.ServiceDeploy{
				ServiceDeployStatus: servicedeploy.ServiceDeployStatus{
					Status: servicedeploy.DEPLOY_STATUS_ROLLBACK_SUCCESS,
				},
			},
			want:   apprelease.MEMBER_REMEDIATION_DONE,
			wantOK: true,
		},
		{
			name: "rollback_failed",
			dep: &servicedeploy.ServiceDeploy{
				ServiceDeployStatus: servicedeploy.ServiceDeployStatus{
					Status: servicedeploy.DEPLOY_STATUS_ROLLBACK_FAILED,
				},
			},
			want:   apprelease.MEMBER_REMEDIATION_FAILED,
			wantOK: true,
		},
		{
			name: "rolling_back",
			dep: &servicedeploy.ServiceDeploy{
				CreateServiceDeploySpec: servicedeploy.CreateServiceDeploySpec{
					DeployIntent: servicedeploy.DEPLOY_INTENT_ROLLBACK,
				},
				ServiceDeployStatus: servicedeploy.ServiceDeployStatus{
					Status: servicedeploy.DEPLOY_STATUS_ROLLING_BACK,
				},
			},
			want:   apprelease.MEMBER_REMEDIATION_ROLLING,
			wantOK: true,
		},
		{
			name: "legacy success + rollback intent",
			dep: &servicedeploy.ServiceDeploy{
				CreateServiceDeploySpec: servicedeploy.CreateServiceDeploySpec{
					DeployIntent: servicedeploy.DEPLOY_INTENT_ROLLBACK,
				},
				ServiceDeployStatus: servicedeploy.ServiceDeployStatus{
					Status: servicedeploy.DEPLOY_STATUS_SUCCESS,
				},
			},
			want:   apprelease.MEMBER_REMEDIATION_DONE,
			wantOK: true,
		},
		{
			name: "forward success ignored",
			dep: &servicedeploy.ServiceDeploy{
				CreateServiceDeploySpec: servicedeploy.CreateServiceDeploySpec{
					DeployIntent: servicedeploy.DEPLOY_INTENT_FORWARD,
				},
				ServiceDeployStatus: servicedeploy.ServiceDeployStatus{
					Status: servicedeploy.DEPLOY_STATUS_SUCCESS,
				},
			},
			wantOK: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := memberStatusFromRollbackDeploy(tc.dep)
			if ok != tc.wantOK {
				t.Fatalf("ok=%v want %v", ok, tc.wantOK)
			}
			if ok && got != tc.want {
				t.Fatalf("status=%s want %s", got, tc.want)
			}
		})
	}
}
