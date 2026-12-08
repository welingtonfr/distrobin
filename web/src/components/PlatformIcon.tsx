import { FaAndroid, FaApple, FaLinux, FaWindows } from 'react-icons/fa6'
import type { Platform } from '../api'

const icons: Record<Platform, typeof FaLinux> = {
  linux: FaLinux,
  windows: FaWindows,
  macos: FaApple,
  android: FaAndroid,
  ios: FaApple,
}

export function PlatformIcon({ platform }: { platform: Platform }) {
  const Icon = icons[platform]
  return <Icon aria-hidden className="size-4 shrink-0" />
}
