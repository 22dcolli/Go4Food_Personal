/* File contains the ListPage, so when we list restaurants */

import SettingsSidebar from "../components/SettingsSidebar";
import Hamburger from "../components/Hamburger";
import { useState } from "react";
import { useSearchParams } from "react-router-dom";

function ListPage() {
    const [settingsOpen, setSettingsOpen] = useState(false);
    const [searchParams] = useSearchParams();
    const search = searchParams.get("search") || "";
    return (
        <div className="list-page">
             <h1>List of Restaurants Temporary</h1>
            {/*Temporary page to be able to go back and forth*/}
            <SettingsSidebar
                settingsOpen={settingsOpen}
                setSettingsOpen={setSettingsOpen}
                iconOption="Results"
            />
            <button onClick={() => {setSettingsOpen(!settingsOpen)}}
                className={"settings-button"}>
                <Hamburger />
            </button>
            <form>
                <input
                    type="text"
                    defaultValue={search}
                />

                <button type="submit">Search</button>
            </form>
            <h2>Results for: {search}</h2>
        </div>
    );
}

export default ListPage;