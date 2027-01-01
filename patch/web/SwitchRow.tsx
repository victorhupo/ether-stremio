import { Switch } from "@braedonsaunders/appkit-ui";

/** A switch on a line of its own, with its name on the left. */
export function SwitchRow({
  label,
  checked,
  onChange,
}: {
  label: string;
  checked: boolean;
  onChange(checked: boolean): void;
}) {
  return (
    <label className="flex items-center justify-between gap-3 text-xs">
      <span className="min-w-0">{label}</span>
      <span className="flex shrink-0">
        <Switch checked={checked} onChange={(e) => onChange(e.target.checked)} />
      </span>
    </label>
  );
}
