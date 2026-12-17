/*
Copyright © 2026 @mdxabu
*/
package cmd

import (
	"log"

	chat "github.com/mdxabu/twich/internals"
	"github.com/spf13/cobra"
)

var (
	twitchUser string
	ytChannel  string
)

// chatCmd represents the chat command
var chatCmd = &cobra.Command{
	Use:   "chat",
	Short: "Read live chat from Twitch, YouTube, or both",
	Long: `This command connects to a Twitch channel's IRC chat and
reads YouTube Live chat using a Python bridge. Provide at least one source;
the Twitch and YouTube flags can be used independently or together.

The YouTube flag accepts a @handle, channel URL, or live video ID. For a
channel, twich automatically resolves its currently active live stream.
YouTube chat requires Python 3 and the packages listed in requirements.txt.`,
	Example: `  twich chat --twitch helpytv --youtube @mkbhd
  twich chat -t helpytv
  twich chat --youtube https://www.youtube.com/@mkbhd
  twich chat -y JFfPyuo67E8`,

	Run: func(cmd *cobra.Command, args []string) {
		if twitchUser == "" && ytChannel == "" {
			log.Fatal("Please provide at least a Twitch username (-t) or a YouTube channel (-y)")
		}

		// Calling the combined function from the internals package.
		// ytChannel can be a @handle, username, URL, or raw video ID —
		// the Python proxy resolves it to the active live stream automatically.
		chat.FetchCombinedChat(twitchUser, ytChannel)
	},
}

func init() {
	rootCmd.AddCommand(chatCmd)

	chatCmd.Flags().StringVarP(&twitchUser, "twitch", "t", "", "Twitch channel username (no #)")
	chatCmd.Flags().StringVarP(&ytChannel, "youtube", "y", "", "YouTube @handle, channel URL, or live video ID")
}
