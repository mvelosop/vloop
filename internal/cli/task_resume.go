package cli

import (
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/mvelosop/vloop/internal/intervention"
	"github.com/mvelosop/vloop/internal/state"
)

func newTaskResume(g *Globals) *cobra.Command {
	var note, decline string
	cmd := &cobra.Command{
		Use:   "resume <id> (--note <text> | --decline <text>)",
		Short: "Answer a task awaiting the operator: back to pending, the answer in its notes, an intervention recorded",
		Long: `Answers a task that awaits the operator (vloop status lists it). With --note
the operator says what they did; with --decline, why not. The task returns to
pending with its attempts unchanged, its notes start with the answer, and one
intervention is recorded from the escalation the driver stored. It commits
nothing, and no session may run it.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			given := cmd.Flags().Changed("note") != cmd.Flags().Changed("decline")
			text, isDecline := note, false
			if cmd.Flags().Changed("decline") {
				text, isDecline = decline, true
			}
			if !given || text == "" {
				return Usage(errors.New("give exactly one of --note and --decline"))
			}
			root, err := g.root()
			if err != nil {
				return err
			}
			var recorded string
			err = amend(g, cmd, func(p *state.Plan) error {
				esc, err := state.Resume(p, args[0], text, isDecline)
				if err != nil {
					return err
				}
				in := intervention.NewInput{
					Summary: esc.Summary, Brief: p.Brief, Phase: "halt", By: "operator",
					Trigger: esc.Trigger, Context: esc.Context, Kind: esc.Kind, Automatable: esc.Automatable, Done: text,
				}
				if isDecline {
					in.Done = "declined: " + text
				}
				if esc.Source == "dispute" {
					if isDecline {
						in.Kind, in.Automatable = "decision", "no"
					} else {
						in.Kind, in.Automatable, in.Origin = "verification-finding", "partly", "plan"
					}
				}
				recorded, err = intervention.Add(root, in, time.Now())
				return err
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s resumed — pending; recorded %s\n", args[0], recorded)
			return nil
		},
	}
	cmd.Flags().StringVar(&note, "note", "", "what the operator did")
	cmd.Flags().StringVar(&decline, "decline", "", "why the operator did not")
	return cmd
}
