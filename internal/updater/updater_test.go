package updater

import "testing"

const sampleManifest = `{
  "schema": 1,
  "products": {
    "windows7": {
      "releases": [
        {
          "version": "0.4.0",
          "date": "2026-12-11",
          "summary": {"zh": "默认在线浏览与 Motion 支持", "en": "Online browsing and Motion support"},
          "notes": "https://github.com/FoloToy/ai-passport-desktop-windows7/releases/tag/v0.4.0",
          "files": [
            {
              "platform": "windows7-x64",
              "name": "AI-Passport-0.4.0-Windows7-x64.zip",
              "size": 8800000,
              "url": "https://s.folotoy.cn/tools/ai-passport-desktop/windows7/v0.4.0/AI-Passport-0.4.0-Windows7-x64.zip"
            },
            {
              "platform": "windows7-x86",
              "name": "AI-Passport-0.4.0-Windows7-x86.zip",
              "size": 8100000,
              "url": "https://s.folotoy.cn/tools/ai-passport-desktop/windows7/v0.4.0/AI-Passport-0.4.0-Windows7-x86.zip"
            }
          ]
        },
        {
          "version": "0.3.1",
          "date": "2026-12-06",
          "summary": "Legacy string summary",
          "notes": "https://github.com/FoloToy/ai-passport-desktop-windows7/releases/tag/v0.3.1",
          "files": [
            {
              "platform": "windows7-x64",
              "name": "AI-Passport-0.3.1-Windows7-x64.zip",
              "size": 8500000,
              "url": "https://s.folotoy.cn/tools/ai-passport-desktop/windows7/v0.3.1/AI-Passport-0.3.1-Windows7-x64.zip"
            }
          ]
        }
      ]
    }
  }
}`

func TestParseFindsNewerArch(t *testing.T) {
	res, err := Parse([]byte(sampleManifest), "0.3.1", "amd64")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if !res.Available || res.LatestVersion != "0.4.0" || res.Platform != "windows7-x64" {
		t.Fatalf("unexpected x64 result: %+v", res)
	}
	if res.SummaryZh == "" || res.SummaryEn == "" {
		t.Fatalf("expected bilingual summary: %+v", res)
	}

	res32, err := Parse([]byte(sampleManifest), "0.3.1-dev", "386")
	if err != nil {
		t.Fatalf("Parse 386 error: %v", err)
	}
	if !res32.Available || res32.Platform != "windows7-x86" || res32.FileName != "AI-Passport-0.4.0-Windows7-x86.zip" {
		t.Fatalf("unexpected x86 result: %+v", res32)
	}
}

func TestParseUpToDate(t *testing.T) {
	res, err := Parse([]byte(sampleManifest), "0.4.0", "amd64")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if res.Available {
		t.Fatalf("expected up-to-date, got %+v", res)
	}
}

func TestParseRejectsUntrustedURL(t *testing.T) {
	bad := `{"products":{"windows7":{"releases":[{"version":"9.9.9","files":[{"platform":"windows7-x64","name":"evil.zip","url":"https://evil.example/evil.zip"}]}]}}}`
	res, err := Parse([]byte(bad), "0.3.1", "amd64")
	if err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	if res.Available {
		t.Fatalf("expected untrusted URL to be ignored, got %+v", res)
	}
}

func TestParseWindows7Global(t *testing.T) {
	raw := `{"products":{"windows7-global":{"releases":[{"version":"0.4.1","date":"2026-12-11","summary":{"zh":"国际版","en":"Global edition"},"files":[{"platform":"windows7-x64","name":"AI-Passport-Global-0.4.1-Windows7-x64.zip","size":12000000,"url":"https://s.folotoy.cn/tools/ai-passport-desktop/windows7-global/v0.4.1/AI-Passport-Global-0.4.1-Windows7-x64.zip"}]}]}}}`
	res, err := ParseForProduct([]byte(raw), "windows7-global", "0.4.0", "amd64")
	if err != nil {
		t.Fatalf("ParseForProduct error: %v", err)
	}
	if !res.Available || res.LatestVersion != "0.4.1" || res.FileName != "AI-Passport-Global-0.4.1-Windows7-x64.zip" {
		t.Fatalf("unexpected global win7 result: %+v", res)
	}
}
