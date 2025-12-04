package db

import (
    "bufio"
    "os"
    "regexp"
    "strings"
    "gorm.io/gorm"
)

func ImportSQL(g *gorm.DB, path string, prefix string) error {
    f, err := os.Open(path)
    if err != nil {
        return err
    }
    defer f.Close()
    r := bufio.NewReader(f)
    var sb strings.Builder
    for {
        line, err := r.ReadString('\n')
        if len(line) > 0 {
            sb.WriteString(line)
        }
        if err != nil {
            break
        }
    }
    content := sb.String()
    parts := splitSQL(content)
    re := regexp.MustCompile("(?i)\\b(lt_[a-zA-Z0-9_]+)\\b")
    for _, p := range parts {
        m := re.FindStringSubmatch(p)
        if len(m) > 1 && strings.HasPrefix(m[1], prefix) {
            _ = g.Exec(p).Error
        }
    }
    return nil
}

func splitSQL(s string) []string {
    out := []string{}
    cur := strings.Builder{}
    inStr := false
    for i := 0; i < len(s); i++ {
        c := s[i]
        if c == '\'' {
            inStr = !inStr
        }
        cur.WriteByte(c)
        if c == ';' && !inStr {
            out = append(out, cur.String())
            cur.Reset()
        }
    }
    if cur.Len() > 0 {
        out = append(out, cur.String())
    }
    return out
}

