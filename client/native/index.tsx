import type { ComponentType } from "react";
import type {
  CapsuleExtensionProps,
  ClientModuleContext,
} from "../shared/hostTypes";
import { antigravityPanel } from "../shared/panel";
import { registerAntigravityResources } from "../shared/resources";
import { AntigravitySettingsView } from "./AntigravitySettingsView";
import { AntigravityWorkspaceView } from "./AntigravityWorkspaceView";

export function apply(
  ctx: ClientModuleContext<ComponentType<CapsuleExtensionProps>, ComponentType>,
  config: Record<string, unknown> = {},
): void {
  if (config && Object.keys(config).length > 0) {
    throw new Error("Antigravity client configuration must be empty");
  }
  registerAntigravityResources(ctx);
  if (ctx.access?.mode !== "shared") {
    ctx.settings?.register(() => <AntigravitySettingsView context={ctx} />);
  }
  ctx.sidebarRightTabs.register(antigravityPanel, (props) => (
    <AntigravityWorkspaceView context={ctx} {...props} />
  ));
}
