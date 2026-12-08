import {addDelegatedEventListener} from '../utils/dom.ts';
import {errorMessage} from '../modules/errors.ts';
import {POST} from '../modules/fetch.ts';
import {showErrorToast} from '../modules/toast.ts';
import {sleep} from '../utils.ts';

// SB archive links (/sb/<ref>.zip|.tar.gz): ask the server to convert and cache the archive, poll until
// it is ready, then start the real download, so a slow conversion shows a loading state instead of
// one long request. Kept from upstream's archive links, which became plain downloads when upstream
// made git archives streamed-only (go-gitea/gitea#40284).
async function onDownloadSBArchive(el: HTMLAnchorElement, e: MouseEvent) {
  e.preventDefault();
  const targetLoading = el.closest('.ui.dropdown') ?? el;
  targetLoading.classList.add('is-loading', 'loading-icon-2px');
  try {
    for (let tryCount = 0; ; tryCount++) {
      const response = await POST(el.href);
      if (!response.ok) throw new Error(`Invalid server response: ${response.status}`);

      const data = await response.json();
      if (data.complete) break;
      await sleep(Math.min((tryCount + 1) * 750, 2000));
    }
    window.location.assign(el.href); // the archive is ready, start real downloading
  } catch (e) {
    console.error(e);
    showErrorToast(`Failed to download the archive: ${errorMessage(e)}`, {duration: 2500});
  } finally {
    targetLoading.classList.remove('is-loading', 'loading-icon-2px');
  }
}

export function initDCSSBArchiveLinks() {
  addDelegatedEventListener<HTMLAnchorElement, MouseEvent>(document, 'click', 'a.archive-link[href*="/sb/"]', onDownloadSBArchive);
}
