import { useState } from "react";
import { Icon } from "../icons/Icon";
import { Alert } from "../components/ui/Alert";
import { Avatar } from "../components/ui/Avatar";
import { AvatarStack } from "../components/ui/AvatarStack";
import { Badge, type BadgeVariant } from "../components/ui/Badge";
import { Button, type ButtonVariant } from "../components/ui/Button";
import { ButtonGroup } from "../components/ui/ButtonGroup";
import { Card } from "../components/ui/Card";
import { CardAction } from "../components/ui/CardAction";
import { CardContent } from "../components/ui/CardContent";
import { CardDescription } from "../components/ui/CardDescription";
import { CardFooter } from "../components/ui/CardFooter";
import { CardHeader } from "../components/ui/CardHeader";
import { CardTitle } from "../components/ui/CardTitle";
import { Checkbox } from "../components/ui/Checkbox";
import { CodeEditor, type Validate } from "../components/ui/CodeEditor";
import { Combobox } from "../components/ui/Combobox";
import { CommandPalette } from "../components/ui/CommandPalette";
import { Dialog } from "../components/ui/Dialog";
import { DropdownMenu } from "../components/ui/DropdownMenu";
import { EmptyState } from "../components/ui/EmptyState";
import { Field } from "../components/ui/Field";
import { Input } from "../components/ui/Input";
import { InputGroup } from "../components/ui/InputGroup";
import { Kbd } from "../components/ui/Kbd";
import { Label } from "../components/ui/Label";
import { ListItem } from "../components/ui/ListItem";
import { Pagination } from "../components/ui/Pagination";
import { Popover } from "../components/ui/Popover";
import { Progress } from "../components/ui/Progress";
import { RadioCard } from "../components/ui/RadioCard";
import { RadioGroup } from "../components/ui/RadioGroup";
import { Segmented } from "../components/ui/Segmented";
import { Select } from "../components/ui/Select";
import { Separator } from "../components/ui/Separator";
import { Sheet } from "../components/ui/Sheet";
import { Skeleton } from "../components/ui/Skeleton";
import { StateBadge } from "../components/ui/StateBadge";
import { StatusIcon, type StatusKind } from "../components/ui/StatusIcon";
import { Switch } from "../components/ui/Switch";
import { Table } from "../components/ui/Table";
import { Tabs } from "../components/ui/Tabs";
import { Textarea } from "../components/ui/Textarea";
import { Tooltip } from "../components/ui/Tooltip";
import { MarkdownEditor } from "../components/MarkdownEditor";
import { toast } from "../components/toastBus";
import { iconNames } from "../icons/Icon";

const buttonVariants: ButtonVariant[] = ["default", "secondary", "outline", "ghost", "destructive", "destructive-outline", "success", "agent", "link"];
const badgeVariants: BadgeVariant[] = ["default", "secondary", "outline", "success", "destructive", "warning", "info", "agent", "lease"];
const statuses: StatusKind[] = ["ok", "err", "run", "warn", "q", "skip", "open", "closed", "pr", "draft"];
const SAMPLE_YAML = "name: build\non:\n  push:\n    branches: [main]\njobs:\n  test:\n    steps:\n      - run: make test\n";
const yamlCheck: Validate = (t) => {
  const i = t.split("\n").findIndex((l) => /^\s*\t/.test(l));
  return i === -1 ? null : { line: i + 1, msg: "tabs are not allowed for indentation" };
};
const langs = [{ value: "go", label: "Go" }, { value: "yaml", label: "YAML" }, { value: "toml", label: "TOML" }, { value: "md", label: "Markdown" }];

function Block({ title, children }: { title: string; children: React.ReactNode }) {
  return <Card className="mb-4"><CardHeader><CardTitle>{title}</CardTitle></CardHeader><CardContent><div className="flex flex-col gap-4">{children}</div></CardContent></Card>;
}

/** Every primitive and editor in one column, in the page's current theme scope. The gallery mounts it twice (light and dark). */
export function GallerySamples() {
  const [lang, setLang] = useState("go");
  const [combo, setCombo] = useState("");
  const [radio, setRadio] = useState("a");
  const [vis, setVis] = useState("private");
  const [on, setOn] = useState(true);
  const [seg, setSeg] = useState("unified");
  const [tab, setTab] = useState("code");
  const [page, setPage] = useState(2);
  const [md, setMd] = useState("Looks good. See #1 and @ada.\n");
  const [code, setCode] = useState(SAMPLE_YAML);
  const [dlg, setDlg] = useState(false);
  const [del, setDel] = useState(false);
  const [sheet, setSheet] = useState(false);
  const [pal, setPal] = useState(false);
  const row = "flex flex-wrap items-center gap-2";
  return (
    <div>
      <Block title="Button">
        <div className={row}>{buttonVariants.map((v) => <Button key={v} variant={v}>{v}</Button>)}</div>
        <div className={row}><Button size="xs">xs</Button><Button size="sm">sm</Button><Button>default</Button><Button size="lg">lg</Button><Button size="icon" variant="outline" aria-label="Add"><Icon name="plus" /></Button><Button loading>Saving</Button><Button disabled>Disabled</Button></div>
        <ButtonGroup aria-label="Diff view"><Button variant="outline" size="sm">Unified</Button><Button variant="outline" size="sm">Split</Button></ButtonGroup>
      </Block>
      <Block title="Badge, label, kbd, status">
        <div className={row}>{badgeVariants.map((v) => <Badge key={v} variant={v}>{v}</Badge>)}</div>
        <div className={row}><Label color="#DF1B41">bug</Label><Label color="#1A8D4F">enhancement</Label><Label color="#9333EA">agent</Label><Kbd>⌘ K</Kbd></div>
        <div className={row}>{statuses.map((s) => <StatusIcon key={s} s={s} />)}</div>
        <div className={row}><StateBadge state="Open" /><StateBadge state="Closed" /><StateBadge state="Merged" /><StateBadge state="Draft" /></div>
        <div className={row}><Avatar name="Ada Lovelace" /><Avatar name="reviewer-bot" kind="agent" /><Avatar name="acme" kind="org" size="lg" /><AvatarStack people={[{ name: "ada" }, { name: "bob" }, { name: "carol" }, { name: "dan" }, { name: "eve" }]} max={3} /></div>
      </Block>
      <Block title="Inputs">
        <Field label="Name" help="Shown on your profile"><Input placeholder="Ada" /></Field>
        <Field label="Email" error="Enter a valid address"><Input defaultValue="nope" /></Field>
        <InputGroup leading={<Icon name="search" />} trailing={<Kbd>/</Kbd>}><input aria-label="Search" placeholder="Search" /></InputGroup>
        <Textarea aria-label="Notes" placeholder="Notes" />
        <div className={row}><Select label="Language" options={langs} value={lang} onChange={setLang} /><Combobox label="Find a language" options={langs} value={combo} onChange={setCombo} /></div>
        <div className={row}><Checkbox label="Remember me" defaultChecked /><Switch label="Notifications" checked={on} onChange={setOn} /><Segmented label="Diff view" value={seg} onChange={setSeg} options={[{ value: "unified", label: "Unified" }, { value: "split", label: "Split" }]} /></div>
        <RadioGroup label="Merge style" value={radio} onChange={setRadio} options={[{ value: "a", label: "Merge commit" }, { value: "b", label: "Squash" }]} inline />
        <div className="grid gap-2 sm:grid-cols-2"><RadioCard name="vis" value="private" checked={vis === "private"} onChange={setVis} title="Private" description="Only people you add" /><RadioCard name="vis" value="public" checked={vis === "public"} onChange={setVis} title="Public" description="Anyone can read" /></div>
      </Block>
      <Block title="Navigation and data">
        <Tabs label="Repository" value={tab} onChange={setTab} tabs={[{ id: "code", label: "Code" }, { id: "issues", label: "Issues", count: 3 }, { id: "pulls", label: "Pull Requests" }]} />
        <Table caption="Members" columns={[{ key: "name", header: "Member" }, { key: "role", header: "Role" }]} rows={[{ id: "1", name: "ada", role: "Owner" }, { id: "2", name: "bob", role: "Write" }]} rowKey={(r) => r.id} />
        <Pagination page={page} pageCount={5} onChange={setPage} />
        <ul className="m-0 list-none rounded-lg border border-border p-0"><ListItem leading={<StatusIcon s="open" />} title="Fix flaky test" meta="#12 opened 2 days ago" trailing={<Badge variant="agent">agent</Badge>} /><ListItem leading={<StatusIcon s="closed" />} title="Update docs" meta="#11 closed" /></ul>
        <Card><CardHeader><div><CardTitle>Card</CardTitle><CardDescription>Header, content, footer</CardDescription></div><CardAction><Button size="sm" variant="outline">Action</Button></CardAction></CardHeader><CardContent>Body</CardContent><CardFooter><Button size="sm">Save</Button></CardFooter></Card>
        <EmptyState icon="issue" title="No Issues yet" description="Open one to start a discussion." />
      </Block>
      <Block title="Markdown editor"><MarkdownEditor label="Comment" value={md} onChange={setMd} owner="acme" repo="demo" suggest rows={4} actions={<Button size="sm">Comment</Button>} /></Block>
      <Block title="Code editor">
        <CodeEditor value={code} onChange={setCode} language="yaml" fileName=".clawhammer/pipeline.yaml" validate={yamlCheck} height={260} actions={<Button size="sm" variant="outline">Validate</Button>} />
      </Block>
      <Block title="Alerts and feedback">
        <Alert variant="info" title="Heads up">Informational message.</Alert>
        <Alert variant="warning" title="Careful">This changes protected branches.</Alert>
        <Alert variant="destructive" title="Failed">Push rejected by a rule.</Alert>
        <Alert variant="agent" title="Agent proposal">A Plan awaits approval.</Alert>
        <Progress value={64} label="Progress" /><Skeleton className="h-4 w-48" /><Separator />
        <div className={row}>
          <Button variant="outline" onClick={() => toast("Saved", "success", { description: "Settings updated" })}>Toast</Button>
          <Button variant="outline" onClick={() => setDlg(true)}>Dialog</Button>
          <Button variant="destructive-outline" onClick={() => setDel(true)}>Typed confirm</Button>
          <Button variant="outline" onClick={() => setSheet(true)}>Sheet</Button>
          <Button variant="outline" onClick={() => setPal(true)}>Command palette</Button>
          <Tooltip text="Tooltip text"><Button variant="ghost" size="icon" aria-label="Info"><Icon name="info" /></Button></Tooltip>
          <Popover label="Clone" trigger={<><Icon name="copy" size={14} />Clone</>} triggerClassName="h-8 rounded-md border border-input px-3 text-[13px]"><p className="w-56 p-1 text-xs">https://git.example.com/acme/demo.git</p></Popover>
          <DropdownMenu label="User menu" trigger={<><Avatar name="Ada" size="sm" /><Icon name="chevDown" size={12} /></>} triggerClassName="h-8 rounded-md border border-input px-2"
            items={[{ type: "label", label: "Signed in as ada" }, { label: "Profile", onSelect: () => {}, shortcut: "G P" }, { label: "Dark theme", onSelect: () => {}, checked: true }, { type: "separator" }, { label: "Sign out", onSelect: () => {}, destructive: true }]} />
        </div>
      </Block>
      <details className="text-xs text-muted-foreground"><summary>Icons ({iconNames.length})</summary><div className="mt-2 flex flex-wrap gap-3">{iconNames.map((n) => <span key={n} title={n} className="inline-flex items-center gap-1"><Icon name={n} size={16} /><code>{n}</code></span>)}</div></details>
      <Dialog open={dlg} title="Rename Repository" description="Links to the old name keep working." onClose={() => setDlg(false)} footer={<><Button variant="outline" onClick={() => setDlg(false)}>Cancel</Button><Button onClick={() => setDlg(false)}>Rename</Button></>}><Input aria-label="New name" defaultValue="demo" /></Dialog>
      <Dialog open={del} title="Delete Repository" description="This cannot be undone." confirmName="acme/demo" confirmLabel="Delete this repository" onClose={() => setDel(false)} onConfirm={() => setDel(false)} />
      <Sheet open={sheet} title="Filters" onClose={() => setSheet(false)}><Checkbox label="Only open" /></Sheet>
      <CommandPalette open={pal} onClose={() => setPal(false)} commands={[{ id: "1", group: "Go", label: "Go to Issues", run: () => {} }, { id: "2", group: "Action", label: "New Repository", hint: "N", run: () => {} }]} />
    </div>
  );
}
