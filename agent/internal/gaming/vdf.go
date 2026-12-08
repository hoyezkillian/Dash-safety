package gaming

import (
	"errors"
	"strings"
)

// Steam range ses réglages dans des fichiers « VDF » (KeyValues), un format texte :
//
//	"AppState"
//	{
//		"appid"   "1245620"
//		"name"    "ELDEN RING"
//	}
//
// Une clé suivie d'une chaîne = une valeur ; suivie de { … } = un bloc.

// KV : un bloc VDF. Les valeurs sont soit des string, soit des KV.
type KV map[string]any

// ParseVDF lit un texte VDF complet.
func ParseVDF(s string) (KV, error) {
	p := &vdfParser{s: s}
	kv, err := p.block(false)
	return kv, err
}

type vdfParser struct {
	s   string
	pos int
}

func (p *vdfParser) skip() {
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		switch {
		case c == ' ' || c == '\t' || c == '\r' || c == '\n':
			p.pos++
		case c == '/' && p.pos+1 < len(p.s) && p.s[p.pos+1] == '/': // commentaire
			for p.pos < len(p.s) && p.s[p.pos] != '\n' {
				p.pos++
			}
		default:
			return
		}
	}
}

func (p *vdfParser) token() (string, bool, error) {
	p.skip()
	if p.pos >= len(p.s) {
		return "", false, nil
	}
	if p.s[p.pos] != '"' { // mot sans guillemets (rare)
		start := p.pos
		for p.pos < len(p.s) && !strings.ContainsRune(" \t\r\n{}\"", rune(p.s[p.pos])) {
			p.pos++
		}
		return p.s[start:p.pos], true, nil
	}
	p.pos++
	var b strings.Builder
	for p.pos < len(p.s) {
		c := p.s[p.pos]
		if c == '\\' && p.pos+1 < len(p.s) {
			n := p.s[p.pos+1]
			switch n {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(n) // \\ et \" (chemins Windows : C:\\Program Files)
			}
			p.pos += 2
			continue
		}
		if c == '"' {
			p.pos++
			return b.String(), true, nil
		}
		b.WriteByte(c)
		p.pos++
	}
	return "", false, errors.New("vdf: guillemet non fermé")
}

func (p *vdfParser) block(nested bool) (KV, error) {
	kv := KV{}
	for {
		p.skip()
		if p.pos >= len(p.s) {
			if nested {
				return kv, errors.New("vdf: accolade non fermée")
			}
			return kv, nil
		}
		if p.s[p.pos] == '}' {
			p.pos++
			if !nested {
				return kv, errors.New("vdf: accolade en trop")
			}
			return kv, nil
		}
		key, ok, err := p.token()
		if err != nil || !ok {
			return kv, err
		}
		p.skip()
		if p.pos < len(p.s) && p.s[p.pos] == '{' {
			p.pos++
			child, err := p.block(true)
			if err != nil {
				return kv, err
			}
			kv[key] = child
			continue
		}
		val, ok, err := p.token()
		if err != nil {
			return kv, err
		}
		if !ok {
			return kv, errors.New("vdf: valeur manquante")
		}
		kv[key] = val
	}
}

// Get suit un chemin de clés sans tenir compte des majuscules (Steam écrit
// parfois "apps", parfois "Apps").
func (kv KV) Get(path ...string) any {
	var cur any = kv
	for _, k := range path {
		m, ok := cur.(KV)
		if !ok {
			return nil
		}
		v, found := m[k]
		if !found {
			for mk, mv := range m {
				if strings.EqualFold(mk, k) {
					v, found = mv, true
					break
				}
			}
		}
		if !found {
			return nil
		}
		cur = v
	}
	return cur
}

func (kv KV) Str(path ...string) string {
	s, _ := kv.Get(path...).(string)
	return s
}

func (kv KV) Block(path ...string) KV {
	b, _ := kv.Get(path...).(KV)
	return b
}
