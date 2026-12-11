package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var personalDigestCmd = &cobra.Command{
	Use:   "personal-digest",
	Short: "Personal digest cron commands (weekly / monthly)",
}

var personalDigestWeeklyCmd = &cobra.Command{
	Use:   "weekly",
	Short: "Send weekly personal digest",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Println("personal-digest weekly: not implemented")
	},
}

var personalDigestMonthlyCmd = &cobra.Command{
	Use:   "monthly",
	Short: "Send monthly personal digest",
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Println("personal-digest monthly: not implemented")
	},
}

func init() {
	personalDigestCmd.AddCommand(personalDigestWeeklyCmd)
	personalDigestCmd.AddCommand(personalDigestMonthlyCmd)
}