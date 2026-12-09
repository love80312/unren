# 互動選單與 TL 語言切換器

## 互動選單

1. 解包 RPA
2. 反編譯 RPYC／RPYMC
3. 解包 RPA + 反編譯 RPYC／RPYMC（1+2）
4. 通通做（1、2、6–9）
5. 全部便利功能（6–9）
6. 開發者模式（SHIFT+O／SHIFT+D）
7. 快速存檔／讀檔（F5／F9）
8. 略過未讀內容
9. 回滾與滾輪操作
10. TL 語言切換器（F6）

選項 3 不修改便利功能；選項 4 不自動安裝可選的 TL 語言切換器；選項 5 僅執行 6–9。

## TL 語言切換器

選項 10 會新增 `game/unren-language.rpy`。遊戲中按 F6 開啟語言選單，清單只讀取 `config.gamedir/tl/` 下已存在的直接子資料夾。選取資料夾名稱後，以 Ren'Py `Language()` action 切換；`Original Text` 會切回預設語言。

這個方法不修改 `screens.rpy`、不覆寫 preferences screen，也不改動 `game_menu`。它使用獨立 overlay screen，避免依賴每款遊戲不同的偏好設定畫面結構。

工具會嘗試將已存在資料夾名稱加入 `renpy.game.script.translator.languages`，兼容部分自訂遊戲未自動登錄語言資料夾的情況。這是 Ren'Py 內部物件，程式採用例外保護；無法存取時不會因此中止遊戲。

注意：語言資料夾必須已存在且包含可用的 Ren'Py 翻譯檔案。新增切換選單不會自動建立翻譯內容。某些遊戲在特定情境會關閉 overlay，該情境下 F6 可能無法開啟。

## 便利功能修正

- 開發者模式只設定 `config.developer = True`；該模式已包含 SHIFT+O 主控台及 SHIFT+D 開發者選單，不再重複設定 `config.console`。
- F5/F9 透過獨立 overlay screen 綁定 `QuickSave()`／`QuickLoad()`，不再假設 `config.underlay[0]` 必然是 Keymap。
- 回滾設定保留遊戲原有 keymap，僅在缺少時追加 PageUp、`mousedown_4`；並在 `dismiss` 缺少時追加 `mousedown_5`。
- 不再替換 `renpy.block_rollback`，因此保留遊戲作者設定的回滾界線。
- 回滾長度和硬限制維持 256；這是擴增範圍，不是無限回滾。
