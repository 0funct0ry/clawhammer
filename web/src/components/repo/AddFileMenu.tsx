import { Icon } from "../../icons/Icon";
import { useNavigate } from "../../router/hooks";
import { encodePath } from "../../lib/browse";
import { DropdownMenu } from "../ui/DropdownMenu";

/**
 * "Add file ▾" menu of the code view toolbar: New file and Upload files in the current directory. Hidden by the caller when the Repository is
 * archived, the ref is not a branch or the viewer is signed out. `dir` is the directory path ("" for the root).
 */
export function AddFileMenu({ base, refName, dir }: { base: string; refName: string; dir: string }) {
  const nav = useNavigate();
  const tail = dir ? `/${encodePath(dir)}` : "";
  return (
    <DropdownMenu label="Add file" trigger={<>Add file ▾</>} align="end" items={[
      { label: "New file", icon: <Icon name="plus" size={14} />, onSelect: () => nav(`${base}/new/${encodePath(refName)}${tail}`) },
      { label: "Upload files", icon: <Icon name="upload" size={14} />, onSelect: () => nav(`${base}/upload/${encodePath(refName)}${tail}`) },
    ]} />
  );
}
