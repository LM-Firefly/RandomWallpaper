// Application paths — derives wallpaper cache and favorites locations.

import { mkdir, exists } from '@tauri-apps/plugin-fs';
import { invoke } from '@tauri-apps/api/core';
import { appCacheDir, pictureDir, downloadDir, join } from '@tauri-apps/api/path';

let _cachedWallpaperDir: string | null = null;
let _portableDataDir: string | null | undefined;

/**
 * Portable mode: active when a `data` folder sits next to the exe (the
 * portable zip ships one). Settings and cached wallpapers then live inside
 * it instead of the OS app-data directories.
 */
export async function portableDataDir(): Promise<string | null> {
    if (_portableDataDir !== undefined) return _portableDataDir;
    try {
        _portableDataDir = (await invoke<string | null>('portable_data_dir')) ?? null;
    } catch {
        _portableDataDir = null;
    }
    return _portableDataDir;
}

/** Directory the extension uses to cache fetched wallpapers. */
export async function wallpaperCacheDir(): Promise<string> {
    if (_cachedWallpaperDir) return _cachedWallpaperDir;
    const root = (await portableDataDir()) ?? (await appCacheDir());
    const dir = await join(root, 'wallpapers');
    if (!(await exists(dir))) {
        await mkdir(dir, { recursive: true });
    }
    _cachedWallpaperDir = dir;
    return dir;
}

/** Default location for "Save for later" / favorites. */
export async function defaultFavoritesDir(): Promise<string> {
    try {
        const p = await pictureDir();
        return await join(p, 'RandomWallpaper');
    } catch {
        try {
            const d = await downloadDir();
            return await join(d, 'RandomWallpaper');
        } catch {
            return 'RandomWallpaper';
        }
    }
}
