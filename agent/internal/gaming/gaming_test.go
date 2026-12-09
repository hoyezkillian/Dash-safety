package gaming

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseVDF(t *testing.T) {
	kv, err := ParseVDF(`"libraryfolders"
{
	// commentaire
	"0" { "path" "C:\\Program Files (x86)\\Steam" "apps" { "1245620" "50000" } }
	"1"
	{
		"path"		"D:\\SteamLibrary"
	}
}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := kv.Str("libraryfolders", "1", "path"); got != `D:\SteamLibrary` {
		t.Fatalf("chemin : %q", got)
	}
	if kv.Str("LIBRARYFOLDERS", "0", "Apps", "1245620") != "50000" {
		t.Fatal("les clés doivent être lues sans tenir compte des majuscules")
	}
	if _, err := ParseVDF(`"a" { "b" "c"`); err == nil {
		t.Fatal("accolade non fermée : erreur attendue")
	}
}

// fakeSteam crée un faux dossier Steam : un compte, deux bibliothèques, Elden Ring installé,
// un jeu joué mais désinstallé, et Proton (à ignorer).
func fakeSteam(t *testing.T) string {
	root := t.TempDir()
	lib2 := filepath.Join(t.TempDir(), "SteamLibrary")
	w := func(p, s string) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(s), 0o644)
	}
	w(filepath.Join(root, "config", "loginusers.vdf"), `"users" { "76561198000000009" { "AccountName" "autre" "PersonaName" "Autre" "Timestamp" "100" } "76561198000000001" { "AccountName" "keywoz" "PersonaName" "Keywoz" "Timestamp" "200" } }`)
	w(filepath.Join(root, "steamapps", "libraryfolders.vdf"), `"libraryfolders" { "0" { "path" "`+strings.ReplaceAll(root, `\`, `\\`)+`" } "1" { "path" "`+strings.ReplaceAll(lib2, `\`, `\\`)+`" } }`)
	w(filepath.Join(lib2, "steamapps", "appmanifest_1245620.acf"), `"AppState" { "appid" "1245620" "name" "ELDEN RING" "SizeOnDisk" "60000000000" }`)
	w(filepath.Join(root, "steamapps", "appmanifest_1493710.acf"), `"AppState" { "appid" "1493710" "name" "Proton Experimental" }`)
	w(filepath.Join(root, "userdata", "39734273", "config", "localconfig.vdf"), `"UserLocalConfigStore" { "Software" { "Valve" { "Steam" { "apps" {
		"1245620" { "LastPlayed" "1765000000" "Playtime" "9000" "Playtime2wks" "300" }
		"1145360" { "LastPlayed" "1700000000" "Playtime" "1200" }
		"7" { "cloud" { "x" "y" } }
	} } } } }`)
	return root
}

func TestReadLocal(t *testing.T) {
	ls := ReadLocal(fakeSteam(t), "")
	if !ls.Found || len(ls.Users) != 2 || ls.Users[0].PersonaName != "Keywoz" { // dernière connexion d'abord
		t.Fatalf("compte : %+v", ls.Users)
	}
	er := ls.games[1245620]
	if er == nil || !er.Installed || er.PlaytimeMinutes != 9000 || er.LastPlayed == nil || er.SizeBytes != 60000000000 {
		t.Fatalf("Elden Ring : %+v", er)
	}
	if h := ls.games[1145360]; h == nil || h.Installed || h.PlaytimeMinutes != 1200 {
		t.Fatalf("jeu désinstallé mais joué : %+v", h)
	}
	if ls.games[1493710] != nil || ls.games[7] != nil {
		t.Fatal("Proton et les entrées sans temps de jeu doivent être ignorés")
	}
}

func TestLibrarySortAndStats(t *testing.T) {
	t1, t2 := time.Now().Add(-time.Hour), time.Now().Add(-48*time.Hour)
	lib := []Game{{AppID: 1, Name: "B", PlaytimeMinutes: 600}, {AppID: 2, Name: "A", LastPlayed: &t2, PlaytimeMinutes: 60}, {AppID: 3, Name: "C", LastPlayed: &t1, Installed: true, Playtime2Weeks: 90}}
	SortLibrary(lib)
	if lib[0].AppID != 3 || lib[1].AppID != 2 || lib[2].AppID != 1 {
		t.Fatalf("ordre : %+v", lib)
	}
	st := ComputeStats(lib, time.Now())
	if st.Games != 3 || st.Installed != 1 || st.TotalHours != 11 || st.Hours2Weeks != 1.5 {
		t.Fatalf("stats : %+v", st)
	}
}

func TestTutorialPrompt(t *testing.T) {
	p := TutorialPrompt("ELDEN RING", 9000, "battre Malenia facilement", []Goal{{Title: "Battre Malenia"}, {Title: "100 h", TargetHours: 100, Done: true}}, []Source{
		{Kind: "note", Title: "Mon build saignement", Description: "Rivers of Blood, 60 arcane"},
		{Kind: "youtube", Title: "Malenia cheese", Author: "Chaîne", Score: 12000, URL: "https://youtu.be/x"},
	})
	for _, want := range []string{"ELDEN RING", "150 h", "[1] (note du joueur) Mon build saignement", "- Battre Malenia (en cours)", "- 100 h (atteint), 100 h visées", "Rivers of Blood", "[2] (vidéo YouTube) Malenia cheese · Chaîne · 12000 avis positifs"} {
		if !strings.Contains(p, want) {
			t.Errorf("il manque %q dans :\n%s", want, p)
		}
	}
}

func TestYouTubeSortsByLikes(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("key") != "k" {
			w.WriteHeader(403)
			return
		}
		switch r.URL.Path {
		case "/search":
			w.Write([]byte(`{"items":[{"id":{"videoId":"a"}},{"id":{"videoId":"b"}}]}`))
		case "/videos":
			w.Write([]byte(`{"items":[{"id":"a","snippet":{"title":"A"},"statistics":{"likeCount":"10"}},{"id":"b","snippet":{"title":"B"},"statistics":{"likeCount":"900","viewCount":"5000"}}]}`))
		}
	}))
	defer srv.Close()
	web := NewWeb()
	web.YouTube = srv.URL
	got, err := web.YouTubeSearch(context.Background(), "k", "elden ring malenia")
	if err != nil || len(got) != 2 || got[0].ID != "b" || got[0].Views != 5000 {
		t.Fatalf("%+v %v", got, err)
	}
	if _, err := web.YouTubeSearch(context.Background(), "mauvaise", "x"); err == nil {
		t.Fatal("clé refusée : erreur attendue")
	}
}

func TestOpenAICompatible(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model    string `json:"model"`
			Messages []struct{ Role, Content string }
		}
		json.NewDecoder(r.Body).Decode(&body)
		if r.URL.Path != "/v1/chat/completions" || body.Model != "llama3" || len(body.Messages) != 2 {
			w.WriteHeader(400)
			return
		}
		w.Write([]byte(`{"choices":[{"message":{"content":"## Tuto"}}]}`))
	}))
	defer srv.Close()
	ai := AISettings{Kind: "openai", BaseURL: srv.URL + "/v1/", Model: "llama3"}
	out, err := ai.Generate(context.Background(), "sys", "q")
	if err != nil || out != "## Tuto" {
		t.Fatalf("%q %v", out, err)
	}
}

func TestStore(t *testing.T) {
	st, err := OpenStore(filepath.Join(t.TempDir(), "gaming.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	ctx := context.Background()
	g, _ := st.AddGoal(ctx, Goal{AppID: 1245620, Title: "Battre Malenia"})
	st.SetGoalDone(ctx, g.ID, true)
	goals, _ := st.Goals(ctx)
	if len(goals) != 1 || !goals[0].Done {
		t.Fatalf("objectifs : %+v", goals)
	}
	n, _, _ := st.SaveNote(ctx, Note{AppID: 1245620, Kind: "build", Title: "Saignement", Content: "v1"})
	n.Content = "v2"
	if _, ok, _ := st.SaveNote(ctx, n); !ok {
		t.Fatal("mise à jour de la note")
	}
	notes, _ := st.Notes(ctx)
	if len(notes) != 1 || notes[0].Content != "v2" {
		t.Fatalf("notes : %+v", notes)
	}
}
