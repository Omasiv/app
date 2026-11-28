import { Button, Disclosure, toast } from "@pressroom/components";
import { useContext, useEffect } from "react";
import {
  isRouteErrorResponse,
  useLocation,
  useNavigate,
  useParams,
  useRouteError,
} from "react-router";
import { ShellContext } from "../shell/ShellContext";

const describe = (e: unknown): { title: string; detail: string } => {
  if (isRouteErrorResponse(e))
    return { title: `${e.status} ${e.statusText}`.trim(), detail: String(e.data ?? "") };
  if (e instanceof Error) return { title: e.message || e.name, detail: e.stack ?? "" };
  return { title: String(e), detail: "" };
};

/**
 * What a screen shows when it throws (ADR 0038's routes, each with this as its errorElement): the
 * window's frame stays, and there is always a way on — try the screen again, go back, go to the
 * site's overview or Home, or reload the whole app. `whole` is the last resort, for an error above
 * every screen (no frame, no shell).
 */
export function RouteError({ whole = false }: { whole?: boolean }) {
  const error = useRouteError();
  const navigate = useNavigate();
  const location = useLocation();
  const { siteId } = useParams();
  const shell = useContext(ShellContext);
  const { title, detail } = describe(error);

  useEffect(() => {
    console.error(error);
    // The broken screen can't save anything now, so it mustn't hold the app with "unsaved changes".
    shell?.setDirty(false);
  }, [error]); // eslint-disable-line react-hooks/exhaustive-deps

  // A new location (even the same address) clears the error and draws the screen again.
  const retry = () => navigate(location.pathname + location.search, { replace: true });
  const reload = () => window.location.reload();
  const copy = () =>
    void navigator.clipboard
      ?.writeText(`${title}\n\n${location.pathname}${location.search}\n\n${detail}`)
      .then(() => void toast({ title: "Details copied", kind: "success" }));

  return (
    <div className={`pr-crash${whole ? " whole" : ""}`} role="alert" aria-labelledby="pr-crash-t">
      <div className="pr-crash-card pr-start">
        <h2 id="pr-crash-t">
          {whole ? "The app ran into a problem" : "This screen ran into a problem"}
        </h2>
        <p className="pr-crash-msg">{title}</p>
        <p className="pr-crash-note">
          {whole
            ? "Reloading starts it again. Your saved drafts and settings are kept."
            : "Nothing else is affected: your saved drafts are safe. Changes this screen hadn't saved may be lost."}
        </p>
        <div className="pr-crash-acts">
          {whole ? (
            <Button variant="primary" onPress={reload}>
              Reload the app
            </Button>
          ) : (
            <>
              <Button variant="primary" onPress={retry}>
                Try again
              </Button>
              {location.key !== "default" && <Button onPress={() => navigate(-1)}>Go back</Button>}
              {siteId && !location.pathname.endsWith("/overview") ? (
                <Button onPress={() => navigate(`/sites/${encodeURIComponent(siteId)}/overview`)}>
                  Site overview
                </Button>
              ) : (
                location.pathname !== "/home" && (
                  <Button onPress={() => navigate("/home")}>Home</Button>
                )
              )}
              <Button onPress={reload}>Reload the app</Button>
            </>
          )}
        </div>
        {detail && (
          <div className="pr-crash-detail">
            <Disclosure summary="Details">
              <pre>{detail}</pre>
              <Button size="small" onPress={copy}>
                Copy details
              </Button>
            </Disclosure>
          </div>
        )}
      </div>
    </div>
  );
}
