// Check GitHub releases for a newer version of the app.
//
// CI publishes a rolling release tagged `prerelease` (not a version tag), so
// the version is read from the installer asset names when the tag itself has
// none. The list endpoint is used on purpose: `/releases/latest` hides
// prereleases and would always 404 here.

import { getVersion } from '@tauri-apps/api/app';
import { Bowl } from './bowl.js';

const RELEASES_API =
    'https://api.github.com/repos/LM-Firefly/RandomWallpaper/releases?per_page=10';

interface GitHubRelease {
    tag_name?: string;
    name?: string;
    html_url?: string;
    prerelease?: boolean;
    draft?: boolean;
    published_at?: string | null;
    assets?: Array<{ name?: string }>;
}

export interface UpdateCheckResult {
    upToDate: boolean;
    currentVersion: string;
    /** '' when no version number could be parsed from the release. */
    latestVersion: string;
    releaseUrl: string;
    prerelease: boolean;
}

export async function checkForUpdate(): Promise<UpdateCheckResult> {
    const currentVersion = await getVersion();

    let releases: GitHubRelease[];
    try {
        const bowl = new Bowl();
        releases = await bowl.sendAndReceiveJson<GitHubRelease[]>(
            bowl.newGetMessage(RELEASES_API, {
                'Accept': 'application/vnd.github+json',
                'X-GitHub-Api-Version': '2022-11-28',
            }),
        );
    } catch (err) {
        if (String(err).includes('HTTP 404'))
            throw new Error('No GitHub releases published yet');
        throw err;
    }

    // Newest non-draft release first; prereleases are included.
    const release = (Array.isArray(releases) ? releases : [])
        .filter((r) => r && !r.draft)
        .sort(
            (a, b) =>
                Date.parse(b.published_at ?? '') - Date.parse(a.published_at ?? ''),
        )[0];
    if (!release) throw new Error('No GitHub releases published yet');

    const latestVersion = releaseVersion(release);

    return {
        upToDate: !latestVersion || !isNewerVersion(latestVersion, currentVersion),
        currentVersion,
        latestVersion,
        releaseUrl:
            String(release.html_url ?? '').trim() ||
            'https://github.com/LM-Firefly/RandomWallpaper/releases',
        prerelease: Boolean(release.prerelease),
    };
}

/** Version number from the tag, else from an installer asset name, else the title. */
function releaseVersion(release: GitHubRelease): string {
    const candidates = [
        release.tag_name ?? '',
        ...(release.assets ?? []).map((a) => a.name ?? ''),
        release.name ?? '',
    ];
    for (const c of candidates) {
        const v = extractVersion(c);
        if (v) return v;
    }
    return '';
}

/** First semver-ish "1.2.3" inside a tag / asset / release name. */
function extractVersion(s: string): string | null {
    return s.match(/\d+\.\d+\.\d+(?:[-+][0-9A-Za-z.-]+)?/)?.[0] ?? null;
}

/** Numeric dotted comparison: "1.2.3" vs "v1.2.3" or "1.2.3-beta" style tags. */
function isNewerVersion(latest: string, current: string): boolean {
    const a = parseVersion(latest);
    const b = parseVersion(current);
    for (let i = 0; i < Math.max(a.length, b.length); i++) {
        const d = (a[i] ?? 0) - (b[i] ?? 0);
        if (d !== 0) return d > 0;
    }
    return false;
}

function parseVersion(v: string): number[] {
    return v
        .trim()
        .replace(/^v/i, '')
        .split(/[.\-+_]/)
        .map((p) => parseInt(p, 10) || 0);
}
