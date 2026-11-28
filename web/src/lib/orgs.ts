/** Organization, Team and access types served by /api/v1/orgs, /owners and /repos/{o}/{r}/access (SPEC §6). */
export interface Org { id: string; slug: string; display_name: string; description: string; member_create: boolean; website: string; location: string; has_avatar: boolean; created_at: string }
export interface OrgInfo { org: Org; role: "owner" | "member" | ""; can_manage: boolean; can_create_repo: boolean }
export interface OrgMember { id: string; username: string; display_name: string; role?: "owner" | "member" }
export interface Team { id: string; org_id: string; slug: string; name: string; default_role: Role }
export interface Grant { subject_kind: "principal" | "team"; subject_id: string; slug: string; name: string; role: Role }
export type Role = "read" | "write" | "admin";
export type Owner = ({ kind: "user"; slug: string; display_name: string }) | ({ kind: "org"; redirect_to?: string } & OrgInfo);
export const ROLES: Role[] = ["read", "write", "admin"];
