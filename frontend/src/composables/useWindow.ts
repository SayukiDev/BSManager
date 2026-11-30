import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Window } from '@wailsio/runtime'

export interface WindowSize {
  width: number
  height: number
}

/** internal/app/app.go の windowWidth/windowHeight と合わせる */
export const MAIN_SIZE: WindowSize = { width: 1200 , height: 860 }
/** セットアップ画面用のコンパクトサイズ（internal/app/app.go の windowMinWidth/windowMinHeight 以上にする） */
export const SETUP_SIZE: WindowSize = { width: 720, height: 620 }

/** タイトルバー用のウィンドウ操作 */
export function useWindowControls() {
  const isMaximised = ref(false)

  async function refresh() {
    try {
      isMaximised.value = await Window.IsMaximised()
    } catch {
      /* Wails 外（ブラウザ）で開いた場合 */
    }
  }

  onMounted(() => {
    void refresh()
    window.addEventListener('resize', refresh)
  })
  onBeforeUnmount(() => {
    window.removeEventListener('resize', refresh)
  })

  async function minimise() {
    try {
      await Window.Minimise()
    } catch {
      /* ignore */
    }
  }
  async function toggleMaximise() {
    try {
      await Window.ToggleMaximise()
    } catch {
      /* ignore */
    }
    void refresh()
  }
  /** ウィンドウを破棄する。アプリはタスクトレイに残り、トレイから開くと新しいウィンドウが作られる */
  async function close() {
    try {
      await Window.Close()
    } catch {
      /* ignore */
    }
  }

  return { isMaximised, minimise, toggleMaximise, close }
}

/** 最大化中でなければウィンドウサイズを変更して中央に置く */
export async function applyWindowSize(size: WindowSize) {
  try {
    if (await Window.IsMaximised()) return
    await Window.SetSize(size.width, size.height)
    await Window.Center()
  } catch (e) {
    console.warn('window resize skipped', e)
  }
}
