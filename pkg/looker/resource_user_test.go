package looker

import (
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/acctest"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	apiclient "github.com/looker-open-source/sdk-codegen/go/sdk/v4"
)

func TestAcc_User(t *testing.T) {
	name := strings.ToUpper(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha))

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: userConfig(name, name, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("looker_user.test", "first_name", name),
					resource.TestCheckResourceAttr("looker_user.test", "last_name", name),
					resource.TestCheckResourceAttr("looker_user.test", "email", fmt.Sprintf("%s@example.com", name)),
					resource.TestCheckResourceAttr("looker_user.test", "send_setup_link_on_create", "false"),
				),
			},
			{
				ResourceName:      "looker_user.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testAccCheckUserDestroy,
	})
}

func TestAcc_UserWithSetupMail(t *testing.T) {
	name := strings.ToUpper(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha))

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: userConfigWithSetupMail(name, name, name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("looker_user.test", "first_name", name),
					resource.TestCheckResourceAttr("looker_user.test", "last_name", name),
					resource.TestCheckResourceAttr("looker_user.test", "email", fmt.Sprintf("%s@example.com", name)),
					resource.TestCheckResourceAttr("looker_user.test", "send_setup_link_on_create", "true"),
				),
			},
		},
		CheckDestroy: testAccCheckUserDestroy,
	})
}

func testAccCheckUserDestroy(s *terraform.State) error {
	client := testAccProvider.Meta().(*apiclient.LookerSDK)

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "looker_user" {
			continue
		}

		userID := rs.Primary.ID

		user, err := client.User(userID, "", nil)
		if err != nil {
			if strings.Contains(err.Error(), "404") {
				return nil // successfully destroyed
			}
			return err
		}

		if *user.Email == rs.Primary.Attributes["email"] {
			return fmt.Errorf("user '%s' still exists", rs.Primary.ID)
		}
	}
	return nil
}

func userConfig(firstName, lastName, email string) string {
	return fmt.Sprintf(`
	resource "looker_user" "test" {
		first_name = "%s"
		last_name = "%s"
		email = "%s@example.com"
	}
	`, firstName, lastName, email)
}

func userConfigWithSetupMail(firstName, lastName, email string) string {
	return fmt.Sprintf(`
	resource "looker_user" "test" {
		first_name = "%s"
		last_name = "%s"
		email = "%s@example.com"
		send_setup_link_on_create = true
	}
	`, firstName, lastName, email)
}

func TestAcc_UserCanManageAPI3Creds(t *testing.T) {
	name := strings.ToUpper(acctest.RandStringFromCharSet(10, acctest.CharSetAlpha))

	resource.ParallelTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: testAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: userConfigWithCanManageAPI3Creds(name, true),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("looker_user.test", "can_manage_api3_creds", "true"),
				),
			},
			{
				Config: userConfigWithCanManageAPI3Creds(name, false),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("looker_user.test", "can_manage_api3_creds", "false"),
				),
			},
			{
				ResourceName:      "looker_user.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
		CheckDestroy: testAccCheckUserDestroy,
	})
}

func userConfigWithCanManageAPI3Creds(name string, canManageAPI3Creds bool) string {
	return fmt.Sprintf(`
	resource "looker_user" "test" {
		first_name = "%s"
		last_name = "%s"
		email = "%s@example.com"
		can_manage_api3_creds = %t
	}
	`, name, name, name, canManageAPI3Creds)
}
