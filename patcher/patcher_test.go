package patcher

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unren/unren-go/files"
)

func TestEnableConsoleBacksUpExistingFileAndIsIdempotent(t *testing.T) {
	gameDir := t.TempDir()
	path := filepath.Join(gameDir, "unren-dev.rpy")
	original := []byte("# user-owned file\nlabel start:\n    return\n")
	if err := os.WriteFile(path, original, 0644); err != nil {
		t.Fatal(err)
	}

	p := New(gameDir, nil)
	if err := p.EnableConsole(); err != nil {
		t.Fatalf("EnableConsole failed: %v", err)
	}

	backup, err := os.ReadFile(path + ".org")
	if err != nil {
		t.Fatalf("original backup was not created: %v", err)
	}
	if string(backup) != string(original) {
		t.Fatalf("backup changed original contents: got %q, want %q", backup, original)
	}

	generated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(generated), "config.developer = True") {
		t.Fatalf("expected generated developer patch, got: %s", generated)
	}
	if strings.Contains(string(generated), "config.console = True") {
		t.Fatal("config.console is redundant when config.developer is True")
	}

	if err := p.EnableConsole(); err != nil {
		t.Fatalf("second EnableConsole call should be idempotent: %v", err)
	}
	backupAfter, err := os.ReadFile(path + ".org")
	if err != nil {
		t.Fatal(err)
	}
	if string(backupAfter) != string(original) {
		t.Fatal("the original backup was modified on the second run")
	}
}

func TestEnableConsoleDoesNotOverwriteUserModifiedPatch(t *testing.T) {
	gameDir := t.TempDir()
	path := filepath.Join(gameDir, "unren-dev.rpy")
	original := []byte("original user data\n")
	if err := os.WriteFile(path, original, 0644); err != nil {
		t.Fatal(err)
	}

	p := New(gameDir, nil)
	if err := p.EnableConsole(); err != nil {
		t.Fatal(err)
	}

	userEdit := []byte("# user modified generated patch\nconfig.console = False\n")
	if err := os.WriteFile(path, userEdit, 0644); err != nil {
		t.Fatal(err)
	}
	if err := p.EnableConsole(); err == nil {
		t.Fatal("expected an error rather than overwriting a user-modified patch")
	}

	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != string(userEdit) {
		t.Fatalf("user edit was overwritten: got %q", actual)
	}
	backup, err := os.ReadFile(path + ".org")
	if err != nil {
		t.Fatal(err)
	}
	if string(backup) != string(original) {
		t.Fatalf("original backup changed: got %q", backup)
	}
}

func TestEnableLanguageSelectorWritesStandaloneScreenIdempotently(t *testing.T) {
	gameDir := t.TempDir()
	p := New(gameDir, nil)
	if err := p.EnableLanguageSelector(); err != nil {
		t.Fatalf("EnableLanguageSelector failed: %v", err)
	}

	path := filepath.Join(gameDir, "unren-language.rpy")
	generated, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(generated)
	if strings.Contains(content, "translator.languages") {
		t.Fatal("language selector must not mutate Ren'Py's internal translator registry")
	}
	for _, required := range []string{
		"config.gamedir",
		"os.listdir(language_root)",
		"_unren_tl_language_directories",
		"renpy.known_languages()",
		"entry in known_languages",
		"config.overlay_screens.append(\"unren_language_hotkey\")",
		"key \"K_F6\" action Show(\"unren_language_menu\")",
		"transform unren_language_button_expand",
		"ease 0.16 xsize 178",
		"SetScreenVariable(\"_unren_language_hovered\", True)",
		"text \"Language (F6)\"",
		"Language(None)",
		"Language(language)",
	} {
		if !strings.Contains(content, required) {
			t.Errorf("language selector is missing %q", required)
		}
	}

	if err := p.EnableLanguageSelector(); err != nil {
		t.Fatalf("second EnableLanguageSelector call should be idempotent: %v", err)
	}
}

func TestEnableQuickSaveDoesNotDependOnFirstUnderlayElement(t *testing.T) {
	gameDir := t.TempDir()
	p := New(gameDir, nil)
	if err := p.EnableQuickSave(); err != nil {
		t.Fatalf("EnableQuickSave failed: %v", err)
	}
	generated, err := os.ReadFile(filepath.Join(gameDir, "unren-quick.rpy"))
	if err != nil {
		t.Fatal(err)
	}
	content := string(generated)
	if strings.Contains(content, "config.underlay[0]") {
		t.Fatal("quick save patch must not assume underlay[0] is a Keymap")
	}
	if !strings.Contains(content, `key "K_F5" action QuickSave()`) || !strings.Contains(content, `key "K_F9" action QuickLoad()`) {
		t.Fatalf("quick save patch does not bind F5/F9: %s", content)
	}
}

func TestRollbackPatchPreservesExistingKeymapAndRollbackBlocks(t *testing.T) {
	contentBytes, err := files.GetRPYContent("unren-rollback.rpy")
	if err != nil {
		t.Fatal(err)
	}
	content := string(contentBytes)
	if strings.Contains(content, "renpy.block_rollback =") || strings.Contains(content, "def unren_noblock") {
		t.Fatal("rollback patch must not remove game-defined rollback restrictions")
	}
	for _, required := range []string{
		"config.keymap.setdefault('rollback', [])",
		"'anyrepeat_K_PAGEUP'",
		"'mousedown_4'",
		"config.keymap.setdefault('dismiss', [])",
		"'mousedown_5'",
		"renpy.config.rollback_length = 256",
	} {
		if !strings.Contains(content, required) {
			t.Errorf("rollback patch is missing %q", required)
		}
	}
}

func TestPatchFilesIncludesLanguageAndSaveLocationPatches(t *testing.T) {
	foundLanguage := false
	foundSave := false
	for _, name := range PatchFiles() {
		if name == "unren-language.rpy" {
			foundLanguage = true
		}
		if name == "unren-save-location.rpy" {
			foundSave = true
		}
	}
	if !foundLanguage {
		t.Fatal("PatchFiles must include unren-language.rpy so RemoveAll can remove it")
	}
	if !foundSave {
		t.Fatal("PatchFiles must include unren-save-location.rpy so RemoveAll can remove it")
	}
}

func TestEnableGameLocalSavesCreatesGameSavesAndDisablesExtraLocations(t *testing.T) {
	gameDir := t.TempDir()
	saveDir := filepath.Join(gameDir, "saves")
	if err := os.Mkdir(saveDir, 0755); err != nil {
		t.Fatal(err)
	}
	oldSave := filepath.Join(saveDir, "existing-save.rpy")
	if err := os.WriteFile(oldSave, []byte("keep existing save"), 0644); err != nil {
		t.Fatal(err)
	}
	p := New(gameDir, nil)
	if err := p.EnableGameLocalSaves(); err != nil {
		t.Fatalf("EnableGameLocalSaves failed: %v", err)
	}

	info, err := os.Stat(saveDir)
	if err != nil {
		t.Fatalf("game/saves directory does not exist: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("game/saves must be a directory")
	}
	entries, err := os.ReadDir(saveDir)
	if err != nil {
		t.Fatalf("could not inspect game/saves after write probe: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "existing-save.rpy" {
		t.Fatalf("existing save files must be preserved and write-probe files removed; entries=%v", entries)
	}
	oldContents, err := os.ReadFile(oldSave)
	if err != nil || string(oldContents) != "keep existing save" {
		t.Fatalf("existing save was changed: contents=%q err=%v", oldContents, err)
	}

	patchPath := filepath.Join(gameDir, "unren-save-location.rpy")
	generated, err := os.ReadFile(patchPath)
	if err != nil {
		t.Fatalf("save-location patch was not created: %v", err)
	}
	content := string(generated)
	earlyIndex := strings.Index(content, "python early:")
	cleanupIndex := strings.Index(content, "init 1101 python:")
	if earlyIndex < 0 || cleanupIndex < 0 || earlyIndex > cleanupIndex {
		t.Fatal("primary game/saves path must be selected in python early before extra save locations are cleared")
	}
	for _, required := range []string{
		"python early:",
		"config.savedir = _unren_save_os.path.join(config.gamedir, \"saves\")",
		"config.save_directory = None",
		"config.extra_savedirs[:] = []",
		"config.has_sync = None",
		"init 1101 python:",
		"getattr(renpy, \"mobile\", False)",
		"getattr(renpy, \"macapp\", False)",
		"getattr(renpy, \"emscripten\", False)",
	} {
		if !strings.Contains(content, required) {
			t.Errorf("save-location patch is missing %q", required)
		}
	}
	if strings.Contains(content, `join(config.gamedir, "save")`) {
		t.Fatal("save-location patch must use plural game/saves, not game/save")
	}

	if err := p.EnableGameLocalSaves(); err != nil {
		t.Fatalf("second EnableGameLocalSaves call should be idempotent: %v", err)
	}
}

func TestEnableGameLocalSavesCreatesSavesDirectoryWhenMissing(t *testing.T) {
	gameDir := t.TempDir()
	saveDir := filepath.Join(gameDir, "saves")
	p := New(gameDir, nil)
	if err := p.EnableGameLocalSaves(); err != nil {
		t.Fatalf("EnableGameLocalSaves should create missing game/saves: %v", err)
	}
	info, err := os.Stat(saveDir)
	if err != nil {
		t.Fatalf("game/saves was not created: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("game/saves must be a directory")
	}
	entries, err := os.ReadDir(saveDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("write-probe file must be removed; entries=%v", entries)
	}
}

func TestRemoveAllPreservesGameLocalSaveData(t *testing.T) {
	gameDir := t.TempDir()
	saveDir := filepath.Join(gameDir, "saves")
	if err := os.Mkdir(saveDir, 0755); err != nil {
		t.Fatal(err)
	}
	saveFile := filepath.Join(saveDir, "slot1.save")
	original := []byte("player save data")
	if err := os.WriteFile(saveFile, original, 0644); err != nil {
		t.Fatal(err)
	}

	p := New(gameDir, nil)
	if err := p.EnableGameLocalSaves(); err != nil {
		t.Fatalf("EnableGameLocalSaves failed: %v", err)
	}
	if err := p.RemoveAll(); err != nil {
		t.Fatalf("RemoveAll failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(gameDir, "unren-save-location.rpy")); !os.IsNotExist(err) {
		t.Fatal("RemoveAll should remove the save-location patch")
	}
	actual, err := os.ReadFile(saveFile)
	if err != nil {
		t.Fatalf("RemoveAll must preserve game/saves data: %v", err)
	}
	if string(actual) != string(original) {
		t.Fatalf("save data changed: got %q, want %q", actual, original)
	}
}

func TestEnableGameLocalSavesRejectsNonDirectorySavePath(t *testing.T) {
	gameDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(gameDir, "saves"), []byte("not a directory"), 0644); err != nil {
		t.Fatal(err)
	}
	p := New(gameDir, nil)
	if err := p.EnableGameLocalSaves(); err == nil {
		t.Fatal("expected a file at game/saves to be rejected")
	}
	if _, err := os.Stat(filepath.Join(gameDir, "unren-save-location.rpy")); !os.IsNotExist(err) {
		t.Fatal("save-location patch must not be installed when game/saves is invalid")
	}
}

func TestEnableGameLocalSavesRejectsSymlinkSaveDirectory(t *testing.T) {
	gameDir := t.TempDir()
	outsideDir := t.TempDir()
	outsideSave := filepath.Join(outsideDir, "external-saves")
	if err := os.Mkdir(outsideSave, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideSave, filepath.Join(gameDir, "saves")); err != nil {
		t.Skipf("symlink creation is unavailable on this platform: %v", err)
	}

	p := New(gameDir, nil)
	if err := p.EnableGameLocalSaves(); err == nil {
		t.Fatal("expected a symlink at game/saves to be rejected")
	}
	if _, err := os.Stat(filepath.Join(gameDir, "unren-save-location.rpy")); !os.IsNotExist(err) {
		t.Fatal("save-location patch must not be installed when game/saves is a symlink")
	}
	entries, err := os.ReadDir(outsideSave)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatal("external save directory must not be modified")
	}
}

func TestWriteFileRefusesSymlinkTarget(t *testing.T) {
	gameDir := t.TempDir()
	outsideDir := t.TempDir()
	outside := filepath.Join(outsideDir, "outside.rpy")
	if err := os.WriteFile(outside, []byte("do not touch"), 0644); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(gameDir, "unren-dev.rpy")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink creation is unavailable on this platform: %v", err)
	}

	p := New(gameDir, nil)
	if err := p.EnableConsole(); err == nil {
		t.Fatal("expected a symlink target to be rejected")
	}
	actual, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != "do not touch" {
		t.Fatalf("symlink target was modified: %q", actual)
	}
}

func TestWriteFilePreservesExistingBackup(t *testing.T) {
	gameDir := t.TempDir()
	path := filepath.Join(gameDir, "unren-dev.rpy")
	backup := path + ".org"
	original := []byte("original data")
	current := []byte("different existing data")
	if err := os.WriteFile(path, current, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(backup, original, 0644); err != nil {
		t.Fatal(err)
	}

	p := New(gameDir, nil)
	if err := p.EnableConsole(); err == nil {
		t.Fatal("expected existing backup conflict to stop replacement")
	}
	actual, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != string(current) {
		t.Fatalf("current file was overwritten: %q", actual)
	}
	actualBackup, err := os.ReadFile(backup)
	if err != nil {
		t.Fatal(err)
	}
	if string(actualBackup) != string(original) {
		t.Fatalf("existing backup was overwritten: %q", actualBackup)
	}
}

func TestWriteFileRecoversWhenBackupMatchesUnchangedOriginal(t *testing.T) {
	gameDir := t.TempDir()
	path := filepath.Join(gameDir, "unren-dev.rpy")
	original := []byte("original file left behind by an interrupted patch run")
	if err := os.WriteFile(path, original, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path+".org", original, 0644); err != nil {
		t.Fatal(err)
	}

	p := New(gameDir, nil)
	if err := p.EnableConsole(); err != nil {
		t.Fatalf("expected safe recovery when current file still matches .org: %v", err)
	}
	backup, err := os.ReadFile(path + ".org")
	if err != nil {
		t.Fatal(err)
	}
	if string(backup) != string(original) {
		t.Fatal("recovery changed the pre-existing backup")
	}
}

func TestWriteFileRejectsSymlinkBackup(t *testing.T) {
	gameDir := t.TempDir()
	outsideDir := t.TempDir()
	path := filepath.Join(gameDir, "unren-dev.rpy")
	backup := path + ".org"
	if err := os.WriteFile(path, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(outsideDir, "backup.txt")
	if err := os.WriteFile(outside, []byte("outside"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, backup); err != nil {
		t.Skipf("symlink creation is unavailable on this platform: %v", err)
	}

	p := New(gameDir, nil)
	if err := p.EnableConsole(); err == nil {
		t.Fatal("expected symlink backup path to be rejected")
	}
	actual, err := os.ReadFile(outside)
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != "outside" {
		t.Fatalf("backup symlink target was modified: %q", actual)
	}
}
