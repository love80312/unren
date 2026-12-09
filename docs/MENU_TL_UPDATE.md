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

選項 10 會新增 `game/unren-language.rpy`。遊戲畫面右上角會顯示可點擊的「Language (F6)」按鈕，也可以按 F6 開啟語言選單。清單只讀取 `config.gamedir/tl/` 下已存在、且已被 Ren'Py 公開 API `renpy.known_languages()` 載入的直接子資料夾。選取資料夾名稱後，以 Ren'Py `Language()` action 切換；「原始語言」會切回原文。

這個方法不修改 `screens.rpy`、不覆寫 preferences screen，也不改動 `game_menu`。它使用獨立 overlay screen，避免依賴每款遊戲不同的偏好設定畫面結構。

語言清單不會自行修改 `renpy.game.script.translator.languages` 等內部資料。只有 Ren'Py 已辨識並載入的語言才會顯示，避免把只有資料夾、卻沒有有效翻譯腳本的項目當成可切換語言。

注意：語言資料夾必須已存在且包含可用的 Ren'Py 翻譯檔案。新增切換選單不會自動建立翻譯內容。某些遊戲在特定情境會關閉 overlay，該情境下 F6 可能無法開啟。

## 便利功能修正

- 開發者模式只設定 `config.developer = True`；該模式已包含 SHIFT+O 主控台及 SHIFT+D 開發者選單，不再重複設定 `config.console`。
- F5/F9 透過獨立 overlay screen 綁定 `QuickSave()`／`QuickLoad()`，不再假設 `config.underlay[0]` 必然是 Keymap。
- 回滾設定保留遊戲原有 keymap，僅在缺少時追加 PageUp、`mousedown_4`；並在 `dismiss` 缺少時追加 `mousedown_5`。
- 不再替換 `renpy.block_rollback`，因此保留遊戲作者設定的回滾界線。
- 回滾長度和硬限制維持 256；這是擴增範圍，不是無限回滾。


## 發佈附件

- 正式編譯包不再包含 Windows x86 主程式；Linux x86 保留。
- RPYC 樣本 17/17 回歸測試仍在 GitHub Actions 執行，逐檔結果只顯示於工作記錄，不產生或上傳 Sample 報告。
- 使用者下載包只包含主程式、Windows x64 便攜解碼器及第三方授權文件。
