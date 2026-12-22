import { act, fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { DesktopUpdater, triggerDesktopUpdateCheck } from '../components/dongfeng/DesktopUpdater'

const mockedCheck = vi.fn()
const mockedRelaunch = vi.fn()

vi.mock('@tauri-apps/plugin-updater', () => ({
  check: (...args: unknown[]) => mockedCheck(...args),
}))

vi.mock('@tauri-apps/plugin-process', () => ({
  relaunch: (...args: unknown[]) => mockedRelaunch(...args),
}))

describe('DesktopUpdater', () => {
  beforeEach(() => {
    mockedCheck.mockReset()
    mockedRelaunch.mockReset()
  })

  afterEach(() => {
    delete (window as unknown as Record<string, unknown>).__TAURI_INTERNALS__
  })

  it('does nothing in normal web browsers without Tauri internals', () => {
    render(<DesktopUpdater />)
    triggerDesktopUpdateCheck()
    expect(mockedCheck).not.toHaveBeenCalled()
    expect(screen.queryByRole('dialog', { name: '客户端更新' })).not.toBeInTheDocument()
  })

  it('shows update dialog, download progress, and relaunches on desktop Tauri', async () => {
    ;(window as unknown as Record<string, unknown>).__TAURI_INTERNALS__ = {}
    const downloadAndInstall = vi.fn(async (onEvent: (event: { event: string; data?: Record<string, number> }) => void) => {
      onEvent({ event: 'Started', data: { contentLength: 1000 } })
      onEvent({ event: 'Progress', data: { chunkLength: 500 } })
      onEvent({ event: 'Finished' })
    })
    mockedCheck.mockResolvedValue({
      version: '0.1.1',
      body: '弃牌区放大加清晰与横屏体验优化',
      downloadAndInstall,
    })

    render(<DesktopUpdater />)
    await act(async () => {
      triggerDesktopUpdateCheck()
    })

    expect(await screen.findByText('发现新版本 v0.1.1')).toBeInTheDocument()
    expect(screen.getByText('弃牌区放大加清晰与横屏体验优化')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('button', { name: '立即更新并重启' }))
    await waitFor(() => {
      expect(downloadAndInstall).toHaveBeenCalledTimes(1)
      expect(mockedRelaunch).toHaveBeenCalledTimes(1)
    })
  })

  it('shows up-to-date message when manually checked and no update exists', async () => {
    ;(window as unknown as Record<string, unknown>).__TAURI_INTERNALS__ = {}
    mockedCheck.mockResolvedValue(null)

    render(<DesktopUpdater />)
    await act(async () => {
      triggerDesktopUpdateCheck()
    })

    expect(await screen.findByText('已是最新版本')).toBeInTheDocument()
  })
})
