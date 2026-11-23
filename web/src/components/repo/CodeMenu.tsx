import { Icon } from "../../icons/Icon";
import { encodePath, repoApi } from "../../lib/browse";
import { ClonePopover } from "../../screens/ClonePopover";
import { Popover } from "../ui/Popover";

/**
 * "Code ▾" popover: the HTTPS / SSH clone panel plus ZIP and TAR.GZ downloads of the current ref, produced by the server's
 * built-in archive writer (GET /repos/{o}/{r}/archive/{ref}.zip|.tar.gz).
 */
export function CodeMenu({ owner, repo, refName, clone }: { owner: string; repo: string; refName: string; clone: { http: string; ssh?: string } }) {
  const href = (ext: string) => `/api/v1${repoApi(owner, repo)}/archive/${encodePath(refName)}.${ext}`;
  return (
    <Popover label="Code" align="end" triggerClassName="h-8 rounded-md bg-primary px-3 text-[13px] font-semibold text-primary-foreground hover:bg-primary-hover"
      trigger={<><Icon name="code" size={14} /> Code ▾</>}>
      <div className="grid w-80 gap-3 p-1">
        <ClonePopover clone={clone} />
        <div className="flex gap-3 border-t border-border pt-2 text-[13px]">
          <a href={href("zip")} download className="flex items-center gap-1.5"><Icon name="download" size={14} />Download ZIP</a>
          <a href={href("tar.gz")} download className="flex items-center gap-1.5"><Icon name="download" size={14} />Download TAR.GZ</a>
        </div>
      </div>
    </Popover>
  );
}
