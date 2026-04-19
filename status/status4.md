# Senior Design Project
## Status Update \#4
13 February 2025

Assel Aljazwe \
Keifer Buss \
Daniel Collins \
Ishita Patel \
Megan Rose

## For each group member:
### Assel Alijazwe
1. **Recap**:
    - My plan was to build the first working version of our restaurant data pipeline by connecting the APIs needed to find restaurants, pull their website content, and identify menu allergens automatically.
    
2. **Tasks Completed**:
    - **Google Places API**: Set up this tool to automatically search the Laramie area for restaurant names, addresses, and website links.
    - **ScraperAPI**: Set up this service to bypass blocks and pull the raw text content from the discovered restaurant websites.
    - **Gemini API**: Set up this AI tool to read through the website text, identify individual menu items, and list their likely allergens.
    - **Integrated Pipeline**: Connected all three tools into one automated system that finds a restaurant (Discovery through Google API), pulls its data (Extraction through ScraperAPI), and analyzes it without manual effort/intervention (Intelligence through Gemini API).
      - **Discovery → Extraction → Intelligence**

3. **Current Blockers**:
    - **Free Trial Constraints**: The limited request rates on the free API trials slowed down the extraction and made the testing process difficult.

4. **Future Steps**:
    - **Find All Restaurants**: Update the search script to move past the 20-result limit so every single restaurant in the area is included in the list.
    - **Batch Processing**: Run the automated system for groups of restaurants at a time to quickly build up the menu database.
    - **Final Data File**: Organize all the collected restaurant and allergen information into a final JSON file format that is ready to be loaded into the database.
    - **Picture and PDF Menus**: Develop a strategy (likely using AWS Textract) to extract menu data from restaurants that only provide their menus as images or PDF files instead of text.

### Daniel Collins

1. Recap
    1. The original plan this week was to begin construction of the database and give assistance to Assel in creating a pipeline for collecting data.
2. Tasks Completed
    1. a) Tasks
        * Completed last status update's goal of synchronizing all my active workstations to the latest version of our project.
        * Based on the complexity of tasks in addition to not fully knowing what the data would look like, switched focus to assisting with the creation of the data collection pipeline.
        * Received the information about funding, so completed work on rudimentary API calls using the free versions of the paid APIs we will eventually use. Compared results with Assel as we both progressed.
        * Happened to meet with an industry professional to discuss proper design techniques for databases in general
    2. b) Metrics
        * All systems are up to date and have properly run all the code we have so far so this was a complete success
        * Helped create the idea of what the data collection would look like end to end. While Assel worked with more of an example of every stage of the pipeline, I worked solely on API calls at the highest level (which is used to find if locations exist).
            * I measure this as a success because it took about 5 hours and it resulted in Assel and I having data to compare
            * Additionally this plays into the information we got about funding, so for now knowing that free versions of the paid APIs we were planning on using can be considered a success as well.
    3. c) Blockers
        * This week the full creation of the database was not achieved as planned.
            * This is primarily because at the start of the two week period we still did not know fully what data could be collected (both in general and in terms of consistency).
            * Additionally having met with a professional who works with a large database, I became unsure if the plan for our database was optimal, so I determined my time was better spent moving forward with the collection pipeline while I discuss with Megan about the plans for the database moving forward and a potential switch from MySQL to PostgreSQL
3. Plan for next two week
    1. The main plan for the next two weeks is to assist Assel in flushing out the pipeline for collecting data. As soon as it works somewhat consistently then I can turn focus back onto the optimization of a database with Megan's help.


### Keifer Buss

1.) My plans included:
- Learning Go regex
- Implementing input sanitization
- Defining, implementing scoring algorithm

2.) Tasks completed:

  A: Descriptions
  - Completed (rough) parallel mergesort in Go with the sync package (https://pkg.go.dev/sync) (~1 hour)
  - Found the go regex package documentation (https://pkg.go.dev/regexp) and learned some matching calls (~1 hour)
  - Prepared search implementation by stuffing functions with pseudocode (~1 hour)
  - Played with [regex101](https://regex101.com) to determine ssome allergen keywords ("no __") (~1 hour)

  B: Metrics:
  In total, I contributed only around 3-4 hours of work spread across 2 weeks. Final line count of code/comments is ~120.

  C: The workload in conjunction to this is at its most extreme. In addition to the career fair and the 17 credit hours I'm taking this semester, I'm in the process of applying to an undergraduate research opportunity with several requirements (one of which is a 1000-1500 word statement). Once I finish applying, I expect to pick up my pace slightly.

3.) For the next two weeks, I plan to implement more keywords in the search bar via regex and capture the relevant subpatterns. Building from that, I plan on completing the scoring algorithm. If time permits, I would like to find a way to parse the sample data Daniel submitted and to research Assel's formatted data from the free Gemini trial. To put it bluntly, I plan to work on lots of regex and subpattern extraction.

### Ishita Patel
1. Recap:
  - The main plan was to work on a basic landing page and get started on some of the other UI pages if possible.
2. Tasks Completed: 

    A) Since the general idea was to work on the landing page, that was where I accomplished most of my tasks. I was able to add a search bar, a filters button that opens the filters side bar, back button associated with the filters side bar, an apply filters button, sliding bars for distance and price, a hamburger menu icon for the settings sidebar, and a back button associated with the settings side bar. The plan was to just implement those basic components, but I got carried away since I wanted things to look pretty, so I started engaging in the CSS to set our background color, add the food floating in the background as a wallpaper, changed the color and sizing of the search bar, and edited the style of the filter, hamburger icon, both back buttons, and the apply filters button to make them resemble our prototype. Some of the styling is accurate, and some will be adjusted a little more later as more components get added first as that takes a little more priority. I also started some research on components that we may need or use in the near future for the UI as well as some research on methods for page rendering without refresh as we will be needing that very shortly.

    B) Meeting wise, I believe we have just met the one time this week for a short time to recap what we have done, but we all know our general roles and what needs to get done. Megan and I have been communicated a lot regarding pull requests as she has been working on connecting many of the buttons I have implemented to the backend to make sure the users inputs are recieved. For hours put in, I would estimate around 10 hours (could maybe be a little more), as some of that time was spent understanding React a little better and what was possible, and the rest go to implementation, styling (as trying to fiddle with CSS to get the desired appearance takes longer than expected), and logic adjustments, especially since I kept breaking the UI, creating deadzones, or logic decided not to be universal. The part that took the longest and caused the most frustration was the button logic strangely as trying to implement two side bars, where only one can be open at a time caused a lot of code readjustment and transition logic adjustment.

    C) From status update 3, the portion of the task left incomplete from the goal set for these 2 weeks was to finish the basic landing page and although it is mostly complete, the icons/buttons on the side bar for the settings needs to be completed, which is a goal for this weekend. I started research into the possibility of adding icons, as linked text is not terrible difficult to implement, but the icons might take some research. I was unable to get that implemented because of the button logic as mentioned previosuly, because the original button logic for the side bar was causing issues when adding a second side bar, so creating new logic that still functioned as needed took some time as well as a busy week that didn't provide enough time to add the icons. Additionally, adding the CSS styling wasn't part of my intial plan, but I felt like looking at a landing page that looked closer to our goal provided more reassurance and a little bit more enjoyment when struggling through the button logic. That took some time away from finishing the landing page, but seeing how most of the componenets are placed, it feels like a worthwhile tradeoff!
4. Next 2 Weeks:
- Within the next 2 weeks, the goal is to most definitely finish the landing page, in terms of all the necessary components, and start progress on some of the other UI pages, preferrably the profile as that is where the dietary restrictions and allergen filters are located.

### Megan Rose
1. I planned to focus on developing a basic home page and integrating the frontend and backend.
2. 
    a.) During the past two weeks, I worked with Ishita on creating the home page, with my role being in helping implement the functionality behind some of the components she added, such as the submit and apply filter button. I used API calls so that the user input from the frontend would be sent to the backend. The application now sends user input as JSON through HTTP requests to the backend, so the information can be used for further use. I also added CORS to the Go backend to enable secure communication between the services. Additionally, I reviewed pull requests by running proposed changes locally before approving them or glancing through the pull request.
   
    b.) Overall, I spent approximately 10-12 hours completing these tasks. Integrating the React frontend with the Go backend required additional research, particularly with CORS configuration. Reviewing pull requests also took time. We have met as a group I believe a couple times which has been helpful, and Ishita and I have communicated frequently working together.
   
    c.) I do feel I worked on the tasks I planned on working on. Although I did not contribute to the implementation of the UI visually, Ishita and I collaborated effectively so I could apply the backend logic.  

3. Over the next few weeks, I plan to continue looking at pull requests, assist where needed, collaborate with Daniel on database planning, and further work on the application with Ishita specifically with backend logic. 


### As a group:

1. There seem to be no changes or deviations from the plan currently as we seem to be pacing well towards the MVP.
2. Confidence Levels:

   Assel: 4.5/5

   Daniel: 4/5

   Keifer: 4/5

   Ishita: 4/5

   Megan: 4.5/5

   Average: 4.2/5
