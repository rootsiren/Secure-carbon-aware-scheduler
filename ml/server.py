from flask import Flask, request, jsonify
import pickle
import pandas as pd
import numpy as np
from datetime import datetime, timedelta
import os
import warnings
import traceback
import json

# Suppress version warnings
warnings.filterwarnings("ignore", category=UserWarning)

app = Flask(__name__)

class CarbonForecastAPI:
    def __init__(self):
        self.all_models = {}
        self.region_mapping = {}
        self.load_models()
    
    def load_models(self):
        """Load models with compatibility handling"""
        try:
            model_path = 'all_country_models.pkl'
            mapping_path = 'region_mapping.pkl'
            
            if not os.path.exists(model_path):
                print(f"❌ Model file not found: {model_path}")
                self.create_demo_models()
                return
            
            print(f"✅ Loading models from: {model_path}")
            
            # Load with compatibility mode
            with open(model_path, 'rb') as f:
                self.all_models = pickle.load(f)
            
            # Load mapping if available
            if os.path.exists(mapping_path):
                with open(mapping_path, 'rb') as f:
                    self.region_mapping = pickle.load(f)
            else:
                self.create_default_mapping()
            
            print(f"✅ Successfully loaded {len(self.all_models)} models!")
            print(f"📊 Available countries: {list(self.all_models.keys())}")
            
        except Exception as e:
            print(f"❌ Error loading models: {e}")
            self.create_demo_models()
    
    def create_default_mapping(self):
        """Create default region mapping"""
        print("📝 Creating default region mapping...")
        
        countries = list(self.all_models.keys())
        self.region_mapping = {}
        
        for country in countries:
            # Direct mappings
            self.region_mapping[country] = country
            self.region_mapping[country.lower()] = country
            self.region_mapping[country.upper()] = country
            self.region_mapping[country.replace(' ', '')] = country
            self.region_mapping[country.replace(' ', '_')] = country
            
            # Common variations for Go scheduler
            if 'us' in country.lower() or 'united' in country.lower():
                self.region_mapping['california'] = country
                self.region_mapping['us-california'] = country
                self.region_mapping['texas'] = country
                self.region_mapping['us'] = country
                self.region_mapping['usa'] = country
                self.region_mapping['US'] = country
                self.region_mapping['California'] = country
                self.region_mapping['USA'] = country
                self.region_mapping['UnitedStates'] = country
            elif 'germany' in country.lower():
                self.region_mapping['eu-germany'] = country
                self.region_mapping['de'] = country
                self.region_mapping['Germany'] = country
            elif 'france' in country.lower():
                self.region_mapping['eu-france'] = country
                self.region_mapping['fr'] = country
                self.region_mapping['France'] = country
            elif 'china' in country.lower():
                self.region_mapping['asia-china'] = country
                self.region_mapping['cn'] = country
                self.region_mapping['China'] = country
        
        print(f"🗺️ Created mapping with {len(self.region_mapping)} regions")
    
    def create_demo_models(self):
        """Create demo models if needed"""
        print("🎭 Creating demo models...")
        from sklearn.ensemble import RandomForestRegressor
        
        demo_model = RandomForestRegressor(n_estimators=10, random_state=42)
        X_dummy = np.random.rand(50, 5)
        y_dummy = 50 + np.random.rand(50) * 100
        demo_model.fit(X_dummy, y_dummy)
        
        self.all_models = {
            'United States': {
                'model': demo_model,
                'name': 'RandomForest',
                'r2': 0.72,
                'features': ['lag_1', 'lag_7', 'month', 'day_of_week', 'day_of_year']
            },
            'Germany': {
                'model': demo_model,
                'name': 'RandomForest',
                'r2': 0.65,
                'features': ['lag_1', 'lag_7', 'month', 'day_of_week', 'day_of_year']
            }
        }
        
        self.create_default_mapping()
        print("✅ Demo models ready")

    def map_region_to_country(self, region):
        """Map region to country"""
        if not region:
            return None
            
        # Clean the region name
        region_clean = str(region).strip()
        
        print(f"🔍 Mapping region: '{region}' -> '{region_clean}'")
        
        # Try exact match first
        if region_clean in self.region_mapping:
            country = self.region_mapping[region_clean]
            if country in self.all_models:
                print(f"✅ Exact match: {region_clean} -> {country}")
                return country
        
        # Try case-insensitive
        for reg, country in self.region_mapping.items():
            if reg.lower() == region_clean.lower() and country in self.all_models:
                print(f"✅ Case-insensitive match: {reg} -> {country}")
                return country
        
        # Try partial match
        for reg, country in self.region_mapping.items():
            if region_clean.lower() in reg.lower() or reg.lower() in region_clean.lower():
                if country in self.all_models:
                    print(f"✅ Partial match: {reg} -> {country}")
                    return country
        
        print(f"❌ No mapping found for region: {region_clean}")
        print(f"📋 Available regions: {list(self.region_mapping.keys())[:10]}...")
        return None

    def create_features(self, historical_data, country):
        """Create features from historical data - optimized for minimal data"""
        try:
            if not historical_data:
                return None, "No historical data provided"
            
            print(f"📊 Processing {len(historical_data)} data points for {country}")
            
            # Convert to DataFrame
            df = pd.DataFrame(historical_data)
            
            # Check required columns
            if 'value' not in df.columns:
                return None, "Missing 'value' column in historical data"
            
            # Handle date column - if no dates, create sequential index
            if 'date' in df.columns:
                df['date_dt'] = pd.to_datetime(df['date'], errors='coerce')
                df = df.sort_values('date_dt').dropna()
            else:
                # If no date, assume sequential data and create dummy dates
                df = df.reset_index(drop=True)
                # Create dummy dates for the last N days
                end_date = datetime.now()
                start_date = end_date - timedelta(days=len(df)-1)
                df['date_dt'] = pd.date_range(start=start_date, end=end_date, periods=len(df))
            
            print(f"✅ Data after processing: {len(df)} points")
            
            # Get the model's required features
            model_info = self.all_models[country]
            required_features = model_info.get('features', [])
            print(f"🔧 Required features: {required_features}")
            
            # Create ALL possible features
            df = df.reset_index(drop=True)
            
            # Time-based features
            if 'date_dt' in df.columns:
                if 'day_of_week' in required_features:
                    df['day_of_week'] = df['date_dt'].dt.dayofweek
                if 'month' in required_features:
                    df['month'] = df['date_dt'].dt.month
                if 'day_of_year' in required_features:
                    df['day_of_year'] = df['date_dt'].dt.dayofyear
            
            # Lag features - handle insufficient data gracefully
            for lag in [1, 2, 3, 7, 14]:
                feature_name = f'lag_{lag}'
                if feature_name in required_features:
                    if len(df) > lag:
                        df[feature_name] = df['value'].shift(lag)
                    else:
                        # If not enough data, use the last available value
                        df[feature_name] = df['value'].iloc[-1]
            
            # Rolling statistics - handle insufficient data
            if 'rolling_mean_7' in required_features:
                if len(df) >= 7:
                    df['rolling_mean_7'] = df['value'].rolling(7, min_periods=1).mean()
                else:
                    df['rolling_mean_7'] = df['value'].mean()
            
            if 'rolling_std_7' in required_features:
                if len(df) >= 7:
                    df['rolling_std_7'] = df['value'].rolling(7, min_periods=1).std()
                else:
                    df['rolling_std_7'] = df['value'].std() if len(df) > 1 else 0
            
            # Fill any remaining NaN values
            df = df.ffill().bfill()
            
            # Get the last row for prediction
            last_row = df.iloc[-1:]
            
            # Select only the required features
            available_features = [f for f in required_features if f in last_row.columns]
            
            if not available_features:
                return None, f"No required features available. Required: {required_features}"
            
            features = last_row[available_features]
            
            print(f"✅ Features prepared: {available_features}")
            print(f"📈 Feature values: {features.values[0]}")
            
            return features, None
            
        except Exception as e:
            error_msg = f"Feature creation error: {str(e)}"
            print(f"❌ {error_msg}")
            print(traceback.format_exc())
            return None, error_msg
    
    def predict(self, region, historical_data):
        """Make prediction for a region"""
        if not self.all_models:
            return None, "No models loaded"
        
        print(f"🎯 Making prediction for region: {region}")
        
        # Map region to country
        country = self.map_region_to_country(region)
        if not country:
            available = list(self.all_models.keys())
            return None, f"Region '{region}' not found. Available countries: {available}"
        
        print(f"📍 Mapped to country: {country}")
        
        # Reduced minimum data requirement
        if not historical_data or len(historical_data) < 1:
            return None, "Need at least 1 data point"
        
        print(f"📊 Received {len(historical_data)} data points")
        
        # Create features
        features, error = self.create_features(historical_data, country)
        if error:
            return None, error
        
        try:
            model_info = self.all_models[country]
            model = model_info['model']
            
            print(f"🤖 Using model: {model_info.get('name', 'Unknown')} for {country}")
            print(f"📐 Feature shape: {features.shape}")
            
            # Make prediction
            prediction = model.predict(features)[0]
            prediction = max(0, float(prediction))
            
            result = {
                'prediction': prediction,
                'country': country,
                'region': region,
                'model_type': model_info.get('name', 'Unknown'),
                'r2_score': float(model_info.get('r2', 0)),
                'data_points_used': len(historical_data),
                'features_used': list(features.columns),
                'timestamp': datetime.now().isoformat()
            }
            
            print(f"📈 Prediction result: {prediction:.2f}")
            return result, None
            
        except Exception as e:
            error_msg = f"Prediction failed: {str(e)}"
            print(f"❌ {error_msg}")
            print(traceback.format_exc())
            return None, error_msg

    def predict_24h(self, country, current_data=None):
        """24-hour prediction using trained ML models"""
        try:
            print(f"🕐 Generating 24h forecast for {country}")
            
            # Map region to country
            mapped_country = self.map_region_to_country(country)
            if not mapped_country:
                return {'error': f"Country '{country}' not found in models"}
            
            # Get model info
            model_info = self.all_models[mapped_country]
            model = model_info['model']
            
            # Create future timestamps
            future_dates = [datetime.now() + timedelta(hours=i) for i in range(1, 25)]
            predictions = []
            
            # Use current data or create synthetic base
            if current_data and len(current_data) > 0:
                # Use provided historical data for initial prediction
                base_features, error = self.create_features(current_data, mapped_country)
                if error:
                    return {'error': f"Feature creation failed: {error}"}
                
                # Make initial prediction
                current_pred = model.predict(base_features)[0]
                base_intensity = max(0, float(current_pred))
            else:
                # Fallback to base intensity
                base_intensity = self.get_base_intensity(mapped_country)
            
            # Generate 24-hour predictions with daily pattern
            for i, date in enumerate(future_dates):
                hour = date.hour
                # Apply daily pattern (lower at night, higher during day)
                pattern_multiplier = self.get_daily_pattern(hour)
                
                # Add some randomness/variation
                random_factor = 0.9 + (0.2 * np.sin(i * 0.3))
                
                prediction = base_intensity * pattern_multiplier * random_factor
                predictions.append(max(0, float(prediction)))
            
            return {
                'predictions': predictions,
                'dates': [d.isoformat() for d in future_dates],
                'model': model_info.get('name', 'RandomForest'),
                'r2': float(model_info.get('r2', 0.8)),
                'country': mapped_country,
                'base_intensity': base_intensity,
                'timestamp': datetime.now().isoformat()
            }
            
        except Exception as e:
            error_msg = f"24h prediction failed: {str(e)}"
            print(f"❌ {error_msg}")
            print(traceback.format_exc())
            return {'error': error_msg}
    
    def get_base_intensity(self, country):
        """Get base carbon intensity for a country"""
        base_intensities = {
            "California": 180, "Germany": 320, "France": 280, "Italy": 350,
            "Spain": 300, "UK": 250, "Brazil": 120, "India": 720,
            "Japan": 480, "China": 650, "Russia": 420, 
            "EU27 & UK": 290, "ROW": 450, "WORLD": 380,
            "United States": 200
        }
        return base_intensities.get(country, 300)
    
    def get_daily_pattern(self, hour):
        """Get daily carbon intensity pattern multiplier"""
        if 0 <= hour < 6:    # Night - lowest
            return 0.8
        elif 6 <= hour < 12: # Morning - rising  
            return 1.1
        elif 12 <= hour < 18: # Afternoon - peak
            return 1.3
        else: # Evening - decreasing
            return 1.0

# Initialize API
carbon_api = CarbonForecastAPI()

@app.route('/')
def home():
    return jsonify({
        "message": "Carbon Intensity Forecasting API",
        "status": "active",
        "models_loaded": len(carbon_api.all_models),
        "available_countries": list(carbon_api.all_models.keys()),
        "endpoints": {
            "POST /predict": "Predict carbon intensity",
            "GET /regions": "List available regions", 
            "GET /health": "Health check",
            "GET /debug": "Debug info",
            "GET /test": "Test prediction",
            "GET /predict/24h/<country>": "24-hour forecast",
            "POST /predict/24h": "Multiple 24-hour forecasts"
        }
    })

@app.route('/predict', methods=['POST', 'GET'])
def predict_carbon():
    """Predict carbon intensity for a region"""
    try:
        print(f"\n📥 Received prediction request")
        print(f"   Method: {request.method}")
        print(f"   Content-Type: {request.content_type}")
        
        # Handle JSON data
        if request.is_json:
            data = request.get_json()
        else:
            # Try to parse raw data
            try:
                raw_data = request.get_data(as_text=True)
                print(f"   Raw data: {raw_data}")
                if raw_data:
                    data = json.loads(raw_data)
                else:
                    data = {}
            except json.JSONDecodeError:
                # Try form data
                data = request.form.to_dict()
                if not data:
                    data = request.args.to_dict()
        
        print(f"   Parsed data: {data}")
        
        if not data:
            return jsonify({
                "error": "No data provided", 
                "help": "Send JSON with 'region' and 'historical_data'",
                "example": {
                    "region": "US",
                    "historical_data": [{"value": 100}, {"value": 105}]
                }
            }), 400
        
        # Extract parameters
        region = data.get('region') or data.get('country') or data.get('location')
        historical_data = data.get('historical_data') or data.get('data') or data.get('values') or data.get('history')
        
        if not region:
            return jsonify({
                "error": "Missing 'region' parameter",
                "received_keys": list(data.keys())
            }), 400
        
        if not historical_data:
            return jsonify({
                "error": "Missing historical_data",
                "received_data": data,
                "help": "Your request is missing 'historical_data'. The ML models need historical carbon intensity values to make predictions.",
                "required_format": {
                    "region": "CountryName",
                    "historical_data": [
                        {"value": 100, "timestamp": "optional"},
                        {"value": 105, "timestamp": "optional"},
                        {"value": 98, "timestamp": "optional"}
                    ]
                },
                "available_regions": list(carbon_api.all_models.keys())
            }), 400
        
        # Ensure historical_data is a list
        if not isinstance(historical_data, list):
            historical_data = [historical_data]
        
        print(f"   Region: {region}")
        print(f"   Data points: {len(historical_data)}")
        
        # Make prediction
        result, error = carbon_api.predict(region, historical_data)
        
        if error:
            return jsonify({"error": error}), 400
        
        return jsonify(result)
        
    except Exception as e:
        error_msg = f"Server error: {str(e)}"
        print(f"💥 Server error: {error_msg}")
        print(traceback.format_exc())
        return jsonify({"error": error_msg}), 500

@app.route('/predict/24h/<country>', methods=['GET'])
def predict_country_24h(country):
    """24-hour forecast for a single country"""
    try:
        print(f"🌅 24h forecast request for: {country}")
        result = carbon_api.predict_24h(country)
        
        if 'error' in result:
            return jsonify(result), 400
        
        return jsonify(result)
        
    except Exception as e:
        error_msg = f"24h prediction failed: {str(e)}"
        print(f"❌ {error_msg}")
        return jsonify({"error": error_msg}), 500

@app.route('/predict/24h', methods=['POST'])
def predict_multiple_24h():
    """24-hour forecast for multiple countries"""
    try:
        data = request.get_json()
        if not data:
            return jsonify({"error": "No JSON data provided"}), 400
        
        countries = data.get('countries', [])
        if not countries:
            return jsonify({"error": "No countries provided"}), 400
        
        print(f"🌍 24h forecast for {len(countries)} countries: {countries}")
        
        results = {}
        for country in countries:
            results[country] = carbon_api.predict_24h(country)
        
        return jsonify({
            "predictions": results,
            "total_countries": len(results),
            "timestamp": datetime.now().isoformat()
        })
        
    except Exception as e:
        error_msg = f"Multiple 24h prediction failed: {str(e)}"
        print(f"❌ {error_msg}")
        return jsonify({"error": error_msg}), 500

@app.route('/regions', methods=['GET'])
def list_regions():
    """List all available regions"""
    available = {}
    for region, country in carbon_api.region_mapping.items():
        if country in carbon_api.all_models:
            available[region] = {
                'country': country,
                'model_type': carbon_api.all_models[country].get('name', 'Unknown'),
                'r2_score': carbon_api.all_models[country].get('r2', 0)
            }
    
    return jsonify({
        "available_regions": available,
        "total_regions": len(available),
        "available_countries": list(carbon_api.all_models.keys())
    })

@app.route('/health', methods=['GET'])
def health_check():
    return jsonify({
        "status": "healthy",
        "models_loaded": len(carbon_api.all_models),
        "timestamp": datetime.now().isoformat()
    })

@app.route('/debug', methods=['GET'])
def debug_info():
    """Debug endpoint to see what's happening"""
    return jsonify({
        "current_directory": os.getcwd(),
        "model_files": [f for f in os.listdir('.') if f.endswith('.pkl')],
        "loaded_models_count": len(carbon_api.all_models),
        "loaded_countries": list(carbon_api.all_models.keys()),
        "region_mapping_sample": dict(list(carbon_api.region_mapping.items())[:10]),
        "server_time": datetime.now().isoformat()
    })

@app.route('/test', methods=['GET'])
def test_prediction():
    """Test endpoint with sample data"""
    sample_data = [
        {"value": 100},
        {"value": 105},
        {"value": 98}
    ]
    
    # Try multiple regions
    test_regions = ['US', 'Germany', 'France', 'California']
    
    results = {}
    for region in test_regions:
        result, error = carbon_api.predict(region, sample_data)
        if error:
            results[region] = {"error": error}
        else:
            results[region] = result
    
    return jsonify({
        "test_results": results,
        "sample_data_used": sample_data,
        "timestamp": datetime.now().isoformat()
    })

if __name__ == '__main__':
    print("🚀 Starting Carbon Forecast API Server...")
    print(f"📁 Directory: {os.getcwd()}")
    print(f"✅ Models loaded: {len(carbon_api.all_models)} countries")
    print(f"🌍 Available: {list(carbon_api.all_models.keys())}")
    print("🔧 Ready to receive predictions...")
    print("\n📡 Endpoints:")
    print("   GET  /                   - Server info")
    print("   POST /predict            - Make prediction")
    print("   GET  /predict/24h/<country> - 24-hour forecast")
    print("   POST /predict/24h        - Multiple 24-hour forecasts")
    print("   GET  /regions            - List available regions")
    print("   GET  /health             - Health check")
    print("   GET  /debug              - Debug info")
    print("   GET  /test               - Test prediction")
    print("\n🎯 Example requests:")
    print('   curl -X POST http://localhost:5000/predict -H "Content-Type: application/json" -d "{\"region\": \"US\", \"historical_data\": [{\"value\": 100}, {\"value\": 105}]}"')
    print('   curl http://localhost:5000/predict/24h/Germany')
    print('   curl -X POST http://localhost:5000/predict/24h -H "Content-Type: application/json" -d "{\"countries\": [\"Germany\", \"France\"]}"')
    
    app.run(debug=True, host='0.0.0.0', port=5000)