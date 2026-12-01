# BSManager
Valve BaseStation電源制御用ツール

## 基本機能
- ベースステーションの電源状態の確認
- ベースステーションの自動オン・オフ制御
  - SteamVRの実行状態とトラッカーの接続数に応じてオン・オフするモードとSteamVRの実行状態だけに応じてオン・オフするモードがあります
- ベースステーションの手動オン・オフ制御
- 単一ベースステーションの手動オン・オフ制御

## 使用
### Windows
1. [Releases](https://github.com/SayukiDev/BSManager/releases) からインストーラーをダウンロードする
2. インストールする
3. BSManager を起動する
4. セットアップ画面に従ってベースステーションのスキャン・登録を行う

### Linux
1. [Releases](https://github.com/SayukiDev/BSManager/releases) からディストリビューションに合ったパッケージをダウンロードする
2. インストールする
   ``` bash
   sudo apt install ./BSManager-*.deb          # Debian / Ubuntu
   sudo dnf install ./BSManager-*.rpm          # Fedora
   sudo pacman -U ./BSManager-*.pkg.tar.zst    # Arch Linux
   ```
3. BSManager を起動する
4. セットアップ画面に従ってベースステーションのスキャン・登録を行う

## 必須条件
- ブルートゥースレシーバーが接続されてる

### Windows
- Windows 10 以上

### Linux
- GTK 4 / WebKitGTK 6.0 (Ubuntu 24.04 以上、Debian 13 以上など)
- BlueZ (`bluetooth.service` が起動していること)
- トレイアイコンの表示には StatusNotifierItem 対応のデスクトップ環境が必要です (GNOME は AppIndicator 拡張機能が必要)

## ビルド
``` bash
# 通常ビルド (ホスト OS 向け)
wails3 build
# インストーラー・パッケージ作成 (Windows: NSIS / Linux: deb, rpm, pkg.tar.zst)
wails3 package
# Linux から Windows 向けにビルド
wails3 build GOOS=windows
```

Linux でのビルドには GTK 4 と WebKitGTK 6.0 の開発パッケージが必要です。
``` bash
sudo apt install build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev   # Debian / Ubuntu
sudo pacman -S base-devel gtk4 webkitgtk-6.0                                     # Arch Linux
```

## ライセンス
本プロジェクトは GNUアフェロ一般公衆ライセンス を基づき発行しております、 被配布者(ユーザー)には使用の自由・二次開発の自由・二次配布（販売含む）の自由などの自由が保証されます。 ただし二次配布の場合必ず同じGNUアフェロ一般公衆ライセンス で発行するよう義務付けられます、 そして二次被配布者には本プロジェクトが被配布者に与えた自由と同じ自由が与えられます、 それらの自由を制限・干渉するあらゆる行為は一切認められません。