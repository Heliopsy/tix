// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/heliopsy/tix/internal/core"
)

// avatarHelp says what a picture is and who may change one, shared by the
// commands that change it.
const avatarHelp = "A picture is drawn instead of your monogram in the browser. It is a PNG, JPEG or WebP " +
	"image of at most 1 MiB and 4096 pixels on each side, cropped to its centre square and stored as a " +
	"128x128 PNG, so none of its metadata is kept. It belongs to your actor in this tenant. You change your " +
	"own; --actor changes another person's or an agent's, which needs the user:admin scope."

// accountAvatarCmd groups the commands that change a picture.
func accountAvatarCmd(g *globals) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "avatar",
		Short: "Set or remove your picture, or an agent's",
		Long:  avatarHelp,
		Args:  noArgs,
		RunE:  helpRunner,
	}
	cmd.AddCommand(accountAvatarSetCmd(g), accountAvatarRmCmd(g))
	return cmd
}

func accountAvatarSetCmd(g *globals) *cobra.Command {
	var actor string
	cmd := &cobra.Command{
		Use:   "set FILE",
		Short: "Upload a picture",
		Long: avatarHelp + "\n\nFILE - reads the image from standard input, which is how it is sent over ssh: " +
			"ssh HOST account avatar set - < me.png. A file's extension must name the format its bytes are.\n\n" +
			"Exit codes: 2 invalid image, 3 unknown actor, 5 permission denied.",
		Example: "  tix account avatar set me.png\n  tix account avatar set - < me.jpg\n" +
			"  tix account avatar set atlas.png --actor atlas",
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			file, err := readAvatarFile(cmd, args[0])
			if err != nil {
				return err
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			out, err := conn.Service.SetActorAvatar(ctx, actor, file)
			if err != nil {
				return err
			}
			return g.render(cmd, out)
		},
	}
	cmd.Flags().StringVar(&actor, "actor", "", "the actor whose picture to set, by handle or identifier (default yourself)")
	return cmd
}

func accountAvatarRmCmd(g *globals) *cobra.Command {
	var actor string
	cmd := &cobra.Command{
		Use:     "rm",
		Aliases: []string{"remove"},
		Short:   "Remove a picture, so the monogram is drawn again",
		Long: avatarHelp + "\n\nRemoving a picture that is not set changes nothing.\n\n" +
			"Exit codes: 3 unknown actor, 5 permission denied.",
		Example: "  tix account avatar rm\n  tix account avatar rm --actor atlas",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			if err := conn.Service.RemoveActorAvatar(ctx, actor); err != nil {
				return err
			}
			ref := actor
			if ref == "" {
				ref = "avatar"
			}
			return g.render(cmd, outcome{Ref: ref, Status: statusOK})
		},
	}
	cmd.Flags().StringVar(&actor, "actor", "", "the actor whose picture to remove, by handle or identifier (default yourself)")
	return cmd
}

// actorAvatarCmd saves an actor's picture.
func actorAvatarCmd(g *globals) *cobra.Command {
	var out string
	cmd := &cobra.Command{
		Use:   "avatar [REF]",
		Short: "Save an actor's picture",
		Long: "Write an actor's picture, a 128x128 PNG, to the file --out names, or to standard output when that is " +
			"not a terminal. With no REF it is your own. Anybody signed in to the tenant may read it.\n\n" +
			"Exit codes: 2 standard output is a terminal and no --out was given, 3 unknown actor or no picture.",
		Example: "  tix actor avatar ada --out ada.png\n  tix actor avatar > me.png",
		Args:    rangeArgs(0, 1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := localFile(cmd, "--out", out); err != nil {
				return err
			}
			if out == "" && writesToTerminal(cmd) {
				return core.Invalid("standard output is a terminal; name a file with --out or redirect the output")
			}
			ref := ""
			if len(args) == 1 {
				ref = args[0]
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			img, err := conn.Service.GetActorAvatar(ctx, ref)
			if err != nil {
				return err
			}
			if out == "" {
				_, err = cmd.OutOrStdout().Write(img.Data)
				return err
			}
			if err := os.WriteFile(out, img.Data, 0o600); err != nil {
				return core.Internal("writing picture to %q: %v", out, err).Wrap(err)
			}
			if ref == "" {
				ref = "avatar"
			}
			return g.render(cmd, outcome{Ref: ref, Status: statusOK})
		},
	}
	cmd.Flags().StringVar(&out, "out", "", "file to write the picture to")
	return cmd
}

// readAvatarFile reads a picture to upload from a file, or from standard input
// for "-". Only the size is checked here, so a huge file is not read whole;
// the server checks everything else.
func readAvatarFile(cmd *cobra.Command, path string) (core.AvatarFile, error) {
	if path == StdinMarker {
		data, err := io.ReadAll(io.LimitReader(cmd.InOrStdin(), core.MaxAvatarBytes+1))
		if e := (*core.Error)(nil); errors.As(err, &e) {
			return core.AvatarFile{}, err
		}
		if err != nil {
			return core.AvatarFile{}, core.Internal("reading standard input").Wrap(err)
		}
		return core.AvatarFile{Data: data}, nil
	}
	if err := localFile(cmd, "FILE", path); err != nil {
		return core.AvatarFile{}, err
	}
	f, err := os.Open(path) // #nosec G304 -- the operator names the file to upload
	if err != nil {
		return core.AvatarFile{}, core.InvalidAvatar("reading picture %q: %v", path, err)
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, core.MaxAvatarBytes+1))
	if err != nil {
		return core.AvatarFile{}, core.InvalidAvatar("reading picture %q: %v", path, err)
	}
	return core.AvatarFile{Name: filepath.Base(path), Data: data}, nil
}
