import { send } from "../../../api/client";
import type { Spotify } from "../../../api/types";
import { useResource } from "../../../api/useResource";
import ConfirmSheet from "../../../components/ConfirmSheet";

const UnlinkSpotify = () => {
  const { refresh } = useResource<Spotify>("/api/spotify");

  return (
    <ConfirmSheet
      title="Unlink Spotify?"
      text="The display stops showing what you play. You can link it again at any time."
      confirmText="Unlink"
      busyText="Unlinking…"
      onConfirm={async () => {
        await send("POST", "/api/spotify/unlink");
        await refresh();
      }}
    />
  );
};

export default UnlinkSpotify;
