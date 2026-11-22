package sshd

import (
	"errors"
	"strings"
)

// Accepted commands (SPEC §7.3).
const (
	cmdUploadPack    = "git-upload-pack"
	cmdReceivePack   = "git-receive-pack"
	cmdUploadArchive = "git-upload-archive"
	cmdWhoami        = "whoami"
)

const maxCommandLen = 4096

// parseExec splits an SSH exec request into a verb and at most one argument. It accepts
// the forms Git clients send, `git-upload-pack '/owner/repo.git'`, with single quotes,
// double quotes or none, and `clawhammer whoami`. Nothing is ever passed to a shell, so
// the parser is strict: anything that would need shell interpretation is refused.
func parseExec(cmd string) (verb, arg string, err error) {
	if len(cmd) > maxCommandLen {
		return "", "", errors.New("command too long")
	}
	words, err := splitWords(cmd)
	if err != nil {
		return "", "", err
	}
	switch {
	case len(words) == 2 && words[0] == "clawhammer" && words[1] == cmdWhoami:
		return cmdWhoami, "", nil
	case len(words) == 2 && (words[0] == cmdUploadPack || words[0] == cmdReceivePack || words[0] == cmdUploadArchive):
		return words[0], words[1], nil
	}
	return "", "", errors.New("unsupported command")
}

// splitWords tokenizes on spaces honouring '...' and "..." quoting. Backslashes, $, `, ;,
// |, &, <, >, (, ), newlines and other control characters outside quotes are refused.
func splitWords(s string) ([]string, error) {
	var words []string
	var cur strings.Builder
	have := false
	var quote rune
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else if r < 0x20 || r == 0x7f {
				return nil, errors.New("control character in argument")
			} else {
				cur.WriteRune(r)
			}
		case r == '\'' || r == '"':
			quote, have = r, true
		case r == ' ':
			if have {
				words = append(words, cur.String())
				cur.Reset()
				have = false
			}
		case strings.ContainsRune("\\$`;|&<>()\n\r\t*?[]{}!#~", r) || r < 0x20 || r == 0x7f:
			return nil, errors.New("shell syntax is not supported")
		default:
			cur.WriteRune(r)
			have = true
		}
	}
	if quote != 0 {
		return nil, errors.New("unterminated quote")
	}
	if have {
		words = append(words, cur.String())
	}
	return words, nil
}

// repoPath turns "/owner/name.git" (or without the leading slash or .git suffix) into
// its two segments. Anything else, including "..", extra segments or empty parts, is refused.
func repoPath(arg string) (owner, name string, ok bool) {
	p := strings.TrimPrefix(arg, "/")
	p = strings.TrimSuffix(p, "/")
	p = strings.TrimSuffix(p, ".git")
	parts := strings.Split(p, "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	for _, s := range parts {
		if s == "." || s == ".." || strings.ContainsAny(s, `\:`) {
			return "", "", false
		}
	}
	return parts[0], parts[1], true
}
