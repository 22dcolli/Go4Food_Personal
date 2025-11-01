<!-- ATTENTION: You should also be updating your Pitch document as well.  Changes to scope, goals, etc, plus any new diagrams you have generated. -->

# Go4Food Senior Design Project
## Intermediate Planning Document
31 October 2025

Assel Aljazwe \
Keifer Buss \
Daniel Collins \
Ishita Patel \
Megan Rose

## Minimum Viable Project
The minimum viable project for Go4Food is an application that focuses on expanding the "Food Near Me" functionality from a typical maps application such that users make more informed decisions in less time. This involves not only implementing the components of a typical food finder, including parsing input, scraping the web, and displaying results, but also adding or otherwise modifying components that focus on finding food quickly as opposed to serving the goals of a broader maps application.

Components absolutely essential to the project (in conjunction with the standard Maps functionality) include new filters, intuitive implementation of filter application, a **strongly** intuitive user interface, an application host, a way to web-scrape restaurant menus, and optimal use of the programming languages **Go** for the backend and **React** for the frontend.

## System Components

The Oct. 21 meeting produced a rough [dependency diagram](/photos/component-dependencies.jpg) which should encapsulate most, if not all, of the minimum viable project:

- **Web Hosting**: We intend for this application to be web-based to create greater accessibility to users while keeping the scope manageable (i.e., only one implementation for one medium is required here). Therefore, we need to find a host for our program.
- **Search Functionality**: This is a major portion of the project, and it can be divided into subparts:
    - **Input Parsing**: We do not want to misinterpret what the user wants (do they want a food item? Restaurant name? Filters??)
    - **Web Scraping**: Go4Food cannot function without any data. This data needs to be collected from online public sources automatically. To comply with information collection laws, we will need to include opt-out functionality for entities who wish for Go4Food not to process their data. Currently this will be accomplished in the disclaimer page by stating if entities do not wish to be included in the Web Scraping process to contact us immediately for the opting out process.
    - **Entry Sorting**: Once we obtain a list of restaurants and their menu items, we need to sort the list by how strong of a match it is with the filters and other input parameters.
    - **Display Results**: On the UI side, the program needs to display each place found in its final order. Each displayed result will be a preview that includes the name, preview photo, review score, distance, and allergen warnings. Upon clicking a preview result, the other results will be temporarily hidden in favor of full selected restaurant information.
- **General Optimization**: What would be the point of making an app intended for quicker decisions if the app itself is relatively slow? We need to ensure the code is optimized, and to do that, we are using Go for concurrency-based programming. This may especially help in obtaining and displaying results from search.
- **UI**: Another strong component of the project. While portions of this can be borrowed heavily from standard Maps applications, new components will need to be introduced as we build functionality. To put it bluntly, don't confuse the hungry user. We will use React to (ideally) reduce UI development time.
    - **Prototype Link**: Link to the current Figma prototype for the UI (if viewing and require access, just ask for permission and it will get approved ASAP): [Go4Food](https://www.figma.com/proto/qYH8MzbFLQ9NGVwvVNsypw/Go4-Food-UI?node-id=1-2&t=zunNjInrQ7EbtPAP-0&scaling=contain&content-scaling=fixed&page-id=0%3A1)
- **Map Display**: This would involve using an API of some sort. The map should display alongside results after searching, and it should (by default) center on the viewer's current location. We can then expand upon this display with UI.
- **Branding**: For this program to be theoretically successful, we need to implement mechanisms of spreading application usage, the most notable of which is branding. How do we advertise this program? Would others be able to recognize the program if it goes widespread?
- **Profile**: The tedium of inputting filters and dietary restrictions upon each search should be eliminated. Profiles are necessary to the expansion of the "Food Near Me" function since they optimize the speed of search input by saving filter presets (distince, rating, preferred cuisine types) and long-term/permanent restrictions (allergies, dietary restrictions, lifestyle) for quick filter input. With profiles, we can remove the assumption that searches are independent of each other.
- **Docker**: We also plan to use Docker, a production environment, to provide consistent and accessible builds across the group.

## Diagrams
- [Dependency Diagram](/photos/component-dependencies.jpg)
- [Figma UI Landing Page Beginning Prototype](/photos/figma-landing-1.mp4)
- [Search User Interaction Flow](/photos/basic-flow-diagram-1a.jpg)

## Tasks, Dependencies
**NOTE**: Several of the coding tasks are independent even considering concurrency since they can be tested sequentially before being implemented concurrently with Go.

- Web Hosting
    **NOTE**: We theoretically do not need to find a host immediately, for we can test the application on a local host.
    - Find web host (ideally free)
    - Migrate project to web host
    - Configure privacy settings
- Search Functionality
    - Input Parsing
        - Key word/phrase library (?)
        - Data sanitization
    - Fetch Data
        - Block data from opted-out companies
        - Find results from database (Need: Database)
        - Scrape web in case of nothing found
    - Data sorting
        - Apply filters (requires filter implementation)
        - Quickly sort data (i.e. dont use $n^2$ algorithms)
        **NOTE**: Concurrency-based mergesort may help here with Go
    - Signal to display data
- UI
    - Dynamic Element Scaling
    - Landing Page
        - Background
        - Logo (Need: Branding design)
        - Search bar
        - Filter tab
            - Add filter metrics
            - Add filter preset saving/loading (need: profile)
            - Add filter input methods
            - Add filter update method (observer? on button press?)
        - Preferences tab
            - Profile shortcut (need: profile page)
            - Add disclaimer
    - Result page
        - List of results (Need: Sorted search results)
            - Result item interface
                - Text metrics
                - Preview photo
                - Click brings restaurant information
        - Restaurant information tab
            - Item + price
            - Pricing categorization (\$ , \$\$ ,  \$\$\$ , etc.)
            - Review Score
            - Website link
            - Contact information
        - Map UI (Need: map display)
        - Filter modification (filter tab reuse? likely dependent on initial filter entries)
    - Profile page
        - Dietary restrictions
            - Add, remove entries
        - Filter presets
            - Addition
            - Modification
            - Deletion
        - Method to switch profiles*
    - Design
        - Primary, secondary, tertiary colors (need: theme colors)
        - High element contrast
        - Icons
        - Use professional padding, font, language
        - Centering, alignment of elements
    - Test if UI is intuitive to use
- Branding
    - Logo Design
    - Theme Colors
- Map Display
    - Research available map APIs
    - Research target map API
    - Implement target map API
- Save Data
    - Format save data
    - Create data saving and loading mechanism
- Web Scraper
    **NOTE**: Likely the biggest hurdle in constructing the project.
    - Plan A: Find menu API call that delivery services like DoorDash allegedly use
    - Plan B: Pray that there exists a standard in menu formatting for easier scraping
    - Plan C: Use AI for website menu formatting
        - Prompt experimentation - decrease hallucination rate and increase rate of parseable output
            - Run simulations multiple times to determine metrics
        - Integrate AI api calls
- Database
    - Decide coding language
    - Format database
        - How to store preview images?
        - Decide entity relationships
        - Determine fields
    - Automatic updates (need: web scraper)
        - Decide period of update
    - Implement data interface
- Legality (Need: Landing page, settings tab)
    - Add method of opting out
    - Add method of checking companies opted out (is it from this company? don't grab data from them)
    - Add method of opting in (for some reason)
