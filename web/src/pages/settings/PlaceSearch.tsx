import { useEffect, useState } from "react";

import type { Place } from "../../api/types";
import { useResource } from "../../api/useResource";
import EmptyState from "../../components/EmptyState";
import Group from "../../components/Group";
import Input from "../../components/Input";
import ResourceView from "../../components/ResourceView";
import Skeleton from "../../components/Skeleton";
import { describePlace } from "../../display/describePlace";
import RowButton from "./RowButton";

// The search service answers nothing shorter
const SHORTEST_QUERY = 2;
const LONGEST_QUERY = 100;
// Long enough that a name being typed is one search rather than one for every letter
const PAUSE_MS = 400;

interface PlaceSearchProps {
  chosen: Place | null;
  /** Resolves to whether the display took it. */
  choose: (place: Place) => Promise<boolean>;
}

/** Finds a place by its name. What was typed stays until a place has been taken. */
const PlaceSearch = ({ chosen, choose }: PlaceSearchProps) => {
  const [typed, setTyped] = useState("");
  const [query, setQuery] = useState("");
  const [isChoosing, setIsChoosing] = useState(false);
  const wanted = typed.trim().length < SHORTEST_QUERY ? "" : typed.trim();

  useEffect(() => {
    const pause = setTimeout(() => setQuery(wanted), PAUSE_MS);
    return () => clearTimeout(pause);
  }, [wanted]);

  const places = useResource<Place[]>(query && `/api/weather/places?q=${encodeURIComponent(query)}`);

  const pick = async (place: Place) => {
    setIsChoosing(true);
    if (await choose(place)) {
      setTyped("");
      setQuery("");
    }
    setIsChoosing(false);
  };

  return (
    <>
      <form
        role="search"
        onSubmit={(event) => {
          event.preventDefault();
          setQuery(wanted);
        }}
      >
        <Group title={chosen ? "Change the place" : "Find a place"}>
          <Input
            type="search"
            label="Search"
            value={typed}
            setValue={setTyped}
            placeholder="Town or city"
            maxLength={LONGEST_QUERY}
          />
        </Group>
      </form>

      {query !== "" && wanted !== "" && (
        <ResourceView
          resource={places}
          errorTitle="Couldn't search for places"
          skeleton={
            <Group title="Found">
              <Skeleton rows={3} />
            </Group>
          }
        >
          {(found) =>
            found.length === 0 ? (
              <EmptyState
                title={`Nothing found for "${query}"`}
                text="Check the spelling, or try the nearest larger town."
              />
            ) : (
              <Group title="Found">
                {found.map((place) => (
                  <RowButton
                    key={`${place.latitude},${place.longitude}`}
                    label={place.name}
                    detail={describePlace(place)}
                    value="Choose"
                    disabled={isChoosing}
                    action={() => void pick(place)}
                  />
                ))}
              </Group>
            )
          }
        </ResourceView>
      )}
    </>
  );
};

export default PlaceSearch;
